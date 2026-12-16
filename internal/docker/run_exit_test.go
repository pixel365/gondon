package docker

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"testing"
	"testing/iotest"
	"time"

	"github.com/moby/moby/api/types/container"
	mobyclient "github.com/moby/moby/client"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	runTestStatus      = 42
	runTestContainerID = "run-container"
	runTestOutput      = "provider output"
	runTestWaitMessage = "container removed"
	runTestWaitError   = "wait for container: " + runTestWaitMessage
)

func TestRunContainerPreservesExitStatus(t *testing.T) {
	for _, testCase := range []struct {
		reader      io.Reader
		name        string
		wantMessage string
		response    container.WaitResponse
		wantStatus  int
		outputError bool
	}{
		{name: "successful run", reader: strings.NewReader(runTestOutput)},
		{
			name: "provider failure", response: container.WaitResponse{StatusCode: runTestStatus},
			reader: strings.NewReader(runTestOutput), wantStatus: runTestStatus,
		},
		{
			name: "output failure after provider failure", response: container.WaitResponse{StatusCode: runTestStatus},
			reader: iotest.ErrReader(io.ErrUnexpectedEOF), wantStatus: runTestStatus, outputError: true,
		},
		{
			name: "output failure after successful exit", reader: iotest.ErrReader(io.ErrUnexpectedEOF),
			outputError: true,
		},
		{
			name: "daemon error with provider status", reader: strings.NewReader(""),
			response: container.WaitResponse{
				StatusCode: runTestStatus, Error: &container.WaitExitError{Message: runTestWaitMessage},
			},
			wantStatus: runTestStatus, wantMessage: runTestWaitError,
		},
		{
			name: "daemon error without provider status", reader: strings.NewReader(""),
			response:    container.WaitResponse{Error: &container.WaitExitError{Message: runTestWaitMessage}},
			wantMessage: runTestWaitError,
		},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			client, _ := newRunExitTestClient(t, testCase.response)
			var output bytes.Buffer

			err := client.runContainer(t.Context(), runTestContainerID, mobyclient.ContainerAttachResult{
				Reader: bufio.NewReader(testCase.reader),
			}, RunRequest{Output: &output})

			if testCase.wantStatus == 0 && !testCase.outputError && testCase.wantMessage == "" {
				require.NoError(t, err)
			} else {
				require.Error(t, err)
			}
			status, found := ExitStatus(err)
			assert.Equal(t, testCase.wantStatus != 0, found)
			assert.Equal(t, testCase.wantStatus, status)
			if testCase.outputError {
				require.ErrorIs(t, err, io.ErrUnexpectedEOF)
				require.ErrorContains(t, err, "read container output")
			}
			if testCase.wantMessage != "" {
				require.ErrorContains(t, err, testCase.wantMessage)
			}
			if err == nil {
				assert.Equal(t, runTestOutput, output.String())
			}
		})
	}
}

func TestRunContainerCancelsOutputDrain(t *testing.T) {
	for _, statusCode := range []int64{0, runTestStatus} {
		t.Run(strconv.FormatInt(statusCode, 10), func(t *testing.T) {
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			reader, writer := io.Pipe()
			defer func() {
				_ = reader.Close()
			}()
			defer func() {
				_ = writer.Close()
			}()
			client, waitConsumed := newRunExitTestClient(t, container.WaitResponse{StatusCode: statusCode})
			done := make(chan error, 1)
			go func() {
				done <- client.runContainer(ctx, runTestContainerID, mobyclient.ContainerAttachResult{
					Reader: bufio.NewReader(reader),
				}, RunRequest{})
			}()

			select {
			case <-waitConsumed:
			case <-time.After(5 * time.Second):
				t.Fatal("container wait result was not consumed")
			}
			cancel()
			select {
			case err := <-done:
				require.ErrorIs(t, err, context.Canceled)
				status, found := ExitStatus(err)
				assert.Equal(t, statusCode != 0, found)
				assert.Equal(t, int(statusCode), status)
			case <-time.After(5 * time.Second):
				t.Fatal("output drain did not stop after cancellation")
			}
		})
	}
}

func newRunExitTestClient(t *testing.T, response container.WaitResponse) (*Client, <-chan struct{}) {
	t.Helper()
	contents, err := json.Marshal(response)
	require.NoError(t, err)
	waitConsumed := make(chan struct{})
	api, err := mobyclient.New(
		mobyclient.WithAPIVersion(mobyclient.MaxAPIVersion),
		mobyclient.WithHTTPClient(&http.Client{Transport: runExitTestTransport(func(
			request *http.Request,
		) (*http.Response, error) {
			assert.Equal(t, http.MethodPost, request.Method)
			result := &http.Response{StatusCode: http.StatusNoContent, Body: http.NoBody}
			if strings.HasSuffix(request.URL.Path, "/wait") {
				assert.Equal(t, string(container.WaitConditionNextExit), request.URL.Query().Get("condition"))
				result.StatusCode = http.StatusOK
				result.Body = &runWaitTestBody{Reader: bytes.NewReader(contents), consumed: waitConsumed}
			} else {
				assertDockerAPIPath(t, request, "/containers/"+runTestContainerID+"/start")
			}

			return result, nil
		})}),
	)
	require.NoError(t, err)
	t.Cleanup(func() {
		require.NoError(t, api.Close())
	})

	return &Client{api: api}, waitConsumed
}

type runExitTestTransport func(*http.Request) (*http.Response, error)

func (transport runExitTestTransport) RoundTrip(request *http.Request) (*http.Response, error) {
	return transport(request)
}

type runWaitTestBody struct {
	io.Reader
	consumed chan struct{}
	once     sync.Once
}

func (body *runWaitTestBody) Close() error {
	body.once.Do(func() { close(body.consumed) })

	return nil
}
