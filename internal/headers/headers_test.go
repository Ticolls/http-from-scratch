package headers

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestHeadersParse(t *testing.T) {
	// Test: Valid single header
	headers := NewHeaders()
	data := []byte("Host: localhost:42069\r\n\r\n")
	n, done, err := headers.Parse(data)
	require.NoError(t, err)
	require.NotNil(t, headers)
	host, ok := headers.Get("host")
	assert.True(t, ok)
	assert.Equal(t, "localhost:42069", host)

	missingkey, ok := headers.Get("missingkey")
	assert.False(t, ok)
	assert.Equal(t, "", missingkey)
	assert.Equal(t, 25, n)
	assert.True(t, done)

	// Valid single header with multiple values
	headers = NewHeaders()
	data = []byte("Set-Person: lane-loves-go\r\nSet-Person: prime-loves-zig\r\nSet-Person: tj-loves-ocaml\r\n\r\n")
	n, done, err = headers.Parse(data)
	require.NoError(t, err)
	require.NotNil(t, headers)

	setPerson, ok := headers.Get("set-person")
	assert.True(t, ok)
	assert.Equal(t, "lane-loves-go,prime-loves-zig,tj-loves-ocaml", setPerson)
	assert.Equal(t, 86, n)
	assert.True(t, done)

	// Valid single header with extra whitespace
	headers = NewHeaders()
	data = []byte("    Host:  localhost:42069     \r\n\r\n")
	n, done, err = headers.Parse(data)
	require.NoError(t, err)
	require.NotNil(t, headers)

	host, ok = headers.Get("host")
	assert.True(t, ok)
	assert.Equal(t, "localhost:42069", host)
	assert.Equal(t, 35, n)
	assert.True(t, done)

	// Test: Valid 2 headers
	headers = NewHeaders()
	data = []byte("Host: localhost:42069\r\n foo:  bar \r\n\r\n")
	n, done, err = headers.Parse(data)
	require.NoError(t, err)
	require.NotNil(t, headers)

	host, ok = headers.Get("host")
	assert.True(t, ok)
	assert.Equal(t, "localhost:42069", host)

	foo, ok := headers.Get("foo")
	assert.True(t, ok)
	assert.Equal(t, "bar", foo)

	missingkey, ok = headers.Get("missingkey")
	assert.False(t, ok)
	assert.Equal(t, "", missingkey)
	assert.Equal(t, 38, n)
	assert.True(t, done)

	// Test: Invalid spacing header
	headers = NewHeaders()
	data = []byte("       Host : localhost:42069       \r\n\r\n")
	n, done, err = headers.Parse(data)
	require.Error(t, err)
	assert.Equal(t, 0, n)
	assert.False(t, done)

	// Test: invalid character in header
	headers = NewHeaders()
	data = []byte("H©st: localhost:42069\r\n\r\n")
	n, done, err = headers.Parse(data)
	require.Error(t, err)
	assert.Equal(t, 0, n)
	assert.False(t, done)

	// Valid done
	headers = NewHeaders()
	data = []byte("\r\n\r\n")
	n, done, err = headers.Parse(data)
	require.NoError(t, err)
	assert.Equal(t, 2, n)
	assert.True(t, done)
}
