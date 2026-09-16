package request

import (
	"io"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type chunkReader struct {
	data         string
	bytesPerRead int
	pos          int
}

// Satisfies the io.Reader interface
func (cr *chunkReader) Read(p []byte) (n int, err error) {
	if cr.pos >= len(cr.data) {
		return 0, io.EOF
	}

	endIndex := min(cr.pos+cr.bytesPerRead, len(cr.data))

	n = copy(p, cr.data[cr.pos:endIndex])
	cr.pos += n

	return n, nil
}

func TestRequestLineParse(t *testing.T) {
	t.Run("Good GET request line", func(t *testing.T) {
		reader := &chunkReader{
			data:         "GET / HTTP/1.1\r\nHost: localhost:42069\r\nUser-Agent: curl/7.81.0\r\nAccept: */*\r\n\r\n",
			bytesPerRead: 89,
		}

		r, err := RequestFromReader(reader)

		require.NoError(t, err)
		require.NotNil(t, r)
		assert.Equal(t, "GET", r.RequestLine.Method)
		assert.Equal(t, "/", r.RequestLine.RequestTarget)
		assert.Equal(t, "1.1", r.RequestLine.HttpVersion)
	})

	t.Run("Good GET request line with path", func(t *testing.T) {
		reader := &chunkReader{
			data:         "GET /coffee HTTP/1.1\r\nHost: localhost:42069\r\nUser-Agent: curl/7.81.0\r\nAccept: */*\r\n\r\n",
			bytesPerRead: 1,
		}

		r, err := RequestFromReader(reader)
		require.NoError(t, err)
		require.NotNil(t, r)
		assert.Equal(t, "GET", r.RequestLine.Method)
		assert.Equal(t, "/coffee", r.RequestLine.RequestTarget)
		assert.Equal(t, "1.1", r.RequestLine.HttpVersion)
	})

	t.Run("Invalid number of parts in request line", func(t *testing.T) {
		reader := &chunkReader{
			data:         "/coffee HTTP/1.1\r\nHost: localhost:42069\r\nUser-Agent: curl/7.81.0\r\nAccept: */*\r\n\r\n",
			bytesPerRead: 1,
		}
		_, err := RequestFromReader(reader)
		require.Error(t, err)
	})

	t.Run("Invalid method", func(t *testing.T) {
		reader := &chunkReader{
			data:         "get /coffee HTTP/1.1\r\n",
			bytesPerRead: 1,
		}
		_, err := RequestFromReader(reader)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "invalid method")
	})

	t.Run("Invalid version", func(t *testing.T) {
		reader := &chunkReader{
			data:         "GET / HTTP/2.0\r\nHost: localhost:42069\r\nUser-Agent: curl/7.81.0\r\nAccept: */*\r\n\r\n",
			bytesPerRead: 1,
		}
		_, err := RequestFromReader(reader)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "invalid HTTP version")
	})

	t.Run("Invalid request", func(t *testing.T) {
		reader := &chunkReader{
			data:         "A",
			bytesPerRead: 1,
		}
		_, err := RequestFromReader(reader)
		require.Error(t, err)
	})
}

func TestHeadersParse(t *testing.T) {
	t.Run("standard headers", func(t *testing.T) {
		reader := &chunkReader{
			data:         "GET / HTTP/1.1\r\nHost: localhost:42069\r\nUser-Agent: curl/7.81.0\r\nAccept: */*\r\n\r\n",
			bytesPerRead: 3,
		}

		req, err := RequestFromReader(reader)
		require.NoError(t, err)
		require.NotNil(t, req)

		assert.Equal(t, "localhost:42069", req.Headers["host"])
		assert.Equal(t, "curl/7.81.0", req.Headers["user-agent"])
		assert.Equal(t, "*/*", req.Headers["accept"])
	})

	t.Run("malformed header", func(t *testing.T) {
		reader := &chunkReader{
			data:         "GET / HTTP/1.1\r\nHost localhost:42069\r\n\r\n",
			bytesPerRead: 3,
		}

		_, err := RequestFromReader(reader)
		require.Error(t, err)
	})
}
