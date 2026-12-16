package elevate

import (
	"testing"

	"github.com/duxlabs-dev/dux-go/elevate"

	"github.com/duxlabs-dev/dux-files/core/internal/fileops"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestElevationIsUnsupported(t *testing.T) {
	var unavailable *fileops.Unavailable
	require.ErrorAs(t, NewClient().Available(), &unavailable)
	assert.Equal(t, elevate.ReasonUnsupported, unavailable.Reason)
}
