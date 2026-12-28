package envsubst

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestGetEnvsubstBytes(t *testing.T) {
	t.Setenv("HOPE_TEST_FOO", "foo-value")
	t.Setenv("HOPE_TEST_BAR", "bar-value")

	t.Run("substitutes allowed variables", func(t *testing.T) {
		got, err := GetEnvsubstBytes([]string{"HOPE_TEST_FOO", "HOPE_TEST_BAR"}, []byte("$HOPE_TEST_FOO and ${HOPE_TEST_BAR}"))
		assert.NoError(t, err)
		assert.Equal(t, "foo-value and bar-value", string(got))
	})

	t.Run("leaves non-allowed variables untouched", func(t *testing.T) {
		got, err := GetEnvsubstBytes([]string{"HOPE_TEST_FOO"}, []byte("$HOPE_TEST_FOO $HOPE_TEST_BAR ${HOPE_TEST_BAR}"))
		assert.NoError(t, err)
		assert.Equal(t, "foo-value $HOPE_TEST_BAR ${HOPE_TEST_BAR}", string(got))
	})

	t.Run("leaves malformed references untouched", func(t *testing.T) {
		got, err := GetEnvsubstBytes([]string{"HOPE_TEST_FOO"}, []byte("$$ $1 $ trailing $"))
		assert.NoError(t, err)
		assert.Equal(t, "$$ $1 $ trailing $", string(got))
	})

	t.Run("errors when a variable is missing from the environment", func(t *testing.T) {
		got, err := GetEnvsubstBytes([]string{"HOPE_TEST_MISSING"}, []byte("$HOPE_TEST_MISSING"))
		assert.Error(t, err)
		assert.Empty(t, got)
	})

	t.Run("returns contents unchanged with no arguments", func(t *testing.T) {
		got, err := GetEnvsubstBytes([]string{}, []byte("$HOPE_TEST_FOO"))
		assert.NoError(t, err)
		assert.Equal(t, "$HOPE_TEST_FOO", string(got))
	})
}

func TestGetEnvsubstBytesArgs(t *testing.T) {
	t.Run("substitutes only the given variables", func(t *testing.T) {
		got, err := GetEnvsubstBytesArgs(map[string]string{"FOO": "foo-value"}, []byte("${FOO} and $FOO and $UNKNOWN"))
		assert.NoError(t, err)
		assert.Equal(t, "foo-value and foo-value and $UNKNOWN", string(got))
	})

	t.Run("substitutes variables absent from the environment", func(t *testing.T) {
		os.Unsetenv("HOPE_TEST_NOT_IN_ENV")
		got, err := GetEnvsubstBytesArgs(map[string]string{"HOPE_TEST_NOT_IN_ENV": "provided"}, []byte("$HOPE_TEST_NOT_IN_ENV"))
		assert.NoError(t, err)
		assert.Equal(t, "provided", string(got))
	})
}
