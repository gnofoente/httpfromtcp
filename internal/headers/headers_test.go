package headers

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMain(t *testing.T) {
	t.Run("valid single header", func(t *testing.T) {
		headers := New()
		data := []byte("Host: localhost:42069\r\n\r\n")
		n, done, err := headers.Parse(data)

		require.NoError(t, err)
		require.NotNil(t, headers)
		assert.Equal(t, "localhost:42069", headers["host"])
		assert.Equal(t, 23, n)
		assert.False(t, done)
	})

	t.Run("valid 2 headers with existing headers", func(t *testing.T) {
		headers := New()
		headers["Content-Type"] = "application/json"
		data := []byte("Content-Type: text/html\r\nHost: localhost:3498\r\n\r\n")
		n, done, err := headers.Parse(data)
		assert.NoError(t, err)
		assert.False(t, done)
		assert.Equal(t, 25, n)
		assert.Equal(t, "text/html", headers["content-type"])
	})

	t.Run("valid header, multiple entries", func(t *testing.T) {
		headers := New()
		want := "lane-loves-go, prime-loves-zig"
		headers["set-person"] = "lane-loves-go"
		raw := "Set-Person: prime-loves-zig\r\n\r\n"
		n, done, err := headers.Parse([]byte(raw))
		assert.NoError(t, err)
		assert.NotEqual(t, 0, n)
		assert.False(t, done)
		assert.Equal(t, want, headers["set-person"])
	})

	t.Run("valid done", func(t *testing.T) {
		headers := New()
		data := []byte("\r\n")
		n, done, err := headers.Parse(data)
		assert.NoError(t, err)
		assert.True(t, done)
		assert.Equal(t, 0, n)
	})

	t.Run("valid single header with extra whitespace", func(t *testing.T) {
		headers := New()
		data := []byte("Host:       localhost:23384     \r\n\r\n")
		n, done, err := headers.Parse(data)
		assert.NoError(t, err)
		assert.False(t, done)
		assert.Equal(t, 34, n)
		assert.Equal(t, "localhost:23384", headers["host"])
	})

	t.Run("invalid spacing header", func(t *testing.T) {
		headers := New()
		data := []byte("       Host: localhost:42069\r\n\r\n")
		n, done, err := headers.Parse(data)
		require.Error(t, err)
		assert.Equal(t, 0, n)
		assert.False(t, done)
	})

	t.Run("invalid character in header key", func(t *testing.T) {
		headers := New()
		data := []byte("H©st: localhost:42069\r\n\r\n")
		n, done, err := headers.Parse(data)
		require.Error(t, err)
		require.Equal(t, 0, n)
		require.False(t, done)
	})
}
