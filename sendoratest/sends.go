package sendoratest

import (
	"bytes"
	"encoding/json/jsontext"
	jsonv2 "encoding/json/v2"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"time"
	"uuid"

	"sendora.se/go/sendora"
)

const (
	// The API's own answers, which its reference gives no example of.
	mismatch = `{"error":"idempotency_key_mismatch","message":"This Idempotency-Key was already used for a ` +
		`different request."}`
	unreadable = `{"error":"invalid_request","message":"The body is not the JSON of the call's request."}`
)

// The API keeps a server's idempotency keys by item: a send's and a
// broadcast's as item 0, and each email of a batch by its index. So a send
// repeated as a batch's first email replays it.
type storedKey struct {
	key  string
	item int
}

// What the first call under a key took: a message, by a send or a batch,
// or a broadcast, as its answer.
type stored struct {
	// The request's canonical JSON, which the API compares a repeat's with.
	canonical string
	message   *acceptedMessage
	broadcast string
}

type acceptedMessage struct {
	id string
	at time.Time
}

type batchAnswer struct {
	Results []jsontext.Value `json:"results"`
}

func (server *Server) send(writer http.ResponseWriter, request *http.Request, example string) {
	body, key, read := readCall(request)
	if !read {
		return
	}

	var email sendora.Email

	canonical, err := readSend(body, &email)
	if err != nil {
		answer(writer, http.StatusBadRequest, unreadable)

		return
	}

	status, answered := server.acceptEmail(Send{IdempotencyKey: key, Emails: []sendora.Email{email}, Body: body},
		canonical, example)
	answer(writer, status, answered)
}

func (server *Server) sendBroadcast(writer http.ResponseWriter, request *http.Request, example string) {
	body, key, read := readCall(request)
	if !read {
		return
	}

	var broadcast sendora.SendBroadcastRequest

	canonical, err := readSend(body, &broadcast)
	if err != nil {
		answer(writer, http.StatusBadRequest, unreadable)

		return
	}

	status, answered := server.acceptBroadcast(Send{IdempotencyKey: key, Broadcast: &broadcast, Body: body},
		canonical, example)
	answer(writer, status, answered)
}

func (server *Server) sendBatch(writer http.ResponseWriter, request *http.Request, example string) {
	body, key, read := readCall(request)
	if !read {
		return
	}

	canonicals, emails, err := readBatch(body)
	if err != nil {
		answer(writer, http.StatusBadRequest, unreadable)

		return
	}

	results := server.acceptBatch(Send{IdempotencyKey: key, Emails: emails, Body: body}, canonicals,
		batchTemplate(example))
	answer(writer, http.StatusOK, string(written(batchAnswer{Results: results})))
}

// A call's body and its key, or false when the client has gone.
func readCall(request *http.Request) ([]byte, string, bool) {
	body, err := io.ReadAll(request.Body)

	return body, request.Header.Get("Idempotency-Key"), err == nil
}

func (server *Server) acceptEmail(sent Send, canonical, example string) (int, string) {
	server.mutex.Lock()
	defer server.mutex.Unlock()

	if earlier, repeated := server.earlier(sent.IdempotencyKey, 0); repeated {
		if earlier.canonical != canonical || earlier.message == nil {
			return http.StatusUnprocessableEntity, mismatch
		}

		return http.StatusOK, string(written(earlier.message.answer(example)))
	}

	message := newMessage()
	server.keep(sent.IdempotencyKey, 0, stored{canonical: canonical, message: &message})
	server.sent = append(server.sent, sent)

	return http.StatusOK, string(written(message.answer(example)))
}

func (server *Server) acceptBroadcast(sent Send, canonical, example string) (int, string) {
	server.mutex.Lock()
	defer server.mutex.Unlock()

	if earlier, repeated := server.earlier(sent.IdempotencyKey, 0); repeated {
		if earlier.canonical != canonical || earlier.broadcast == "" {
			return http.StatusUnprocessableEntity, mismatch
		}

		return http.StatusOK, earlier.broadcast
	}

	accepted := readExample[sendora.AcceptedBroadcast](example)
	accepted.BroadcastID, accepted.SubmittedAt = uuid.NewV4().String(), time.Now()
	accepted.Total = int64(len(sent.Broadcast.Messages))

	answered := string(written(accepted))
	server.keep(sent.IdempotencyKey, 0, stored{canonical: canonical, broadcast: answered})
	server.sent = append(server.sent, sent)

	return http.StatusOK, answered
}

// The batch is recorded unless each of its emails repeated an earlier one
// under its key.
func (server *Server) acceptBatch(sent Send, canonicals []string, template sendora.AcceptedBatchItem,
) []jsontext.Value {
	server.mutex.Lock()
	defer server.mutex.Unlock()

	refusing := server.refusing
	server.refusing = map[int]string{}

	for index := range refusing {
		if index >= len(canonicals) {
			server.tb.Errorf("sendoratest: RefuseNext refused the email at index %d, but the batch held %d", index,
				len(canonicals))
		}
	}

	results := make([]jsontext.Value, 0, len(canonicals))
	fresh := false

	for index, canonical := range canonicals {
		result, replayed := server.batchItem(sent.IdempotencyKey, index, canonical, refusing[index], template)
		results = append(results, result)
		fresh = fresh || !replayed
	}

	if fresh {
		server.sent = append(server.sent, sent)
	}

	return results
}

// The email's item, and whether it replayed an earlier send.
func (server *Server) batchItem(key string, index int, canonical, refusal string,
	template sendora.AcceptedBatchItem,
) (jsontext.Value, bool) {
	if refusal != "" {
		return refusedItem(index, refusal), false
	}

	if earlier, repeated := server.earlier(key, index); repeated {
		if earlier.canonical != canonical || earlier.message == nil {
			return refusedItem(index, mismatch), false
		}

		return acceptedItem(template, index, *earlier.message, true), true
	}

	message := newMessage()
	server.keep(key, index, stored{canonical: canonical, message: &message})

	return acceptedItem(template, index, message, false), false
}

// A call without a key repeats nothing.
func (server *Server) earlier(key string, item int) (stored, bool) {
	if key == "" {
		return stored{}, false
	}

	earlier, found := server.stored[storedKey{key: key, item: item}]

	return earlier, found
}

func (server *Server) keep(key string, item int, first stored) {
	server.stored[storedKey{key: key, item: item}] = first
}

func newMessage() acceptedMessage {
	return acceptedMessage{id: uuid.NewV4().String(), at: time.Now()}
}

func (message acceptedMessage) answer(example string) *sendora.AcceptedEmail {
	accepted := readExample[sendora.AcceptedEmail](example)
	accepted.MessageID, accepted.SubmittedAt = message.id, message.at

	return accepted
}

func batchTemplate(example string) sendora.AcceptedBatchItem {
	return readExample[struct {
		Results []sendora.AcceptedBatchItem `json:"results"`
	}](example).Results[0]
}

func acceptedItem(template sendora.AcceptedBatchItem, index int, message acceptedMessage, replayed bool,
) jsontext.Value {
	template.Index, template.MessageID, template.SubmittedAt = int64(index), message.id, message.at
	template.Replayed = replayed

	return written(template)
}

// A refused email of a batch has its index and its status beside the keys
// of the error that a send of it alone would get.
func refusedItem(index int, refusal string) jsontext.Value {
	return jsontext.Value(`{"index":` + strconv.Itoa(index) + `,"status":"error",` + refusal[1:])
}

// The body's canonical JSON, and the body read back into the SDK's request.
func readSend[T any](body []byte, request *T) (string, error) {
	canonical := jsontext.Value(bytes.Clone(body))

	err := canonical.Canonicalize()
	if err == nil {
		err = readBack(body, request)
	}

	return string(canonical), err
}

// Each email's canonical JSON, which the API compares a repeat's with, and
// each email read back.
func readBatch(body []byte) ([]string, []sendora.Email, error) {
	var items []jsontext.Value

	err := jsonv2.Unmarshal(body, &items)
	if err != nil {
		return nil, nil, fmt.Errorf("sendoratest: a batch is a list: %w", err)
	}

	canonicals := make([]string, len(items))
	emails := make([]sendora.Email, len(items))

	for index, item := range items {
		canonicals[index], err = readSend(item, &emails[index])
		if err != nil {
			return nil, nil, err
		}
	}

	return canonicals, emails, nil
}

// The SDK writes an address without a name as the address alone, which v2
// reads into no struct.
func readBack[T any](body []byte, request *T) error {
	err := jsonv2.Unmarshal(body, request, jsonv2.WithUnmarshalers(jsonv2.UnmarshalFromFunc(readAddress)))
	if err != nil {
		return fmt.Errorf("sendoratest: the body does not read back: %w", err)
	}

	return nil
}

func readAddress(decoder *jsontext.Decoder, address *sendora.Address) error {
	var read struct {
		Email string `json:"email"`
		Name  string `json:"name"`
	}

	var err error
	if decoder.PeekKind() == jsontext.KindString {
		err = jsonv2.UnmarshalDecode(decoder, &read.Email)
	} else {
		err = jsonv2.UnmarshalDecode(decoder, &read)
	}

	// mutator-disable-next-line branch/if, equivalent: v2 fails the whole body on a failed decode too
	if err != nil {
		return fmt.Errorf("sendoratest: an address: %w", err)
	}

	*address = sendora.Address{Email: read.Email, Name: read.Name}

	return nil
}
