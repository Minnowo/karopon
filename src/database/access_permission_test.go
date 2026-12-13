package database

import (
	"os"
	"regexp"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// uiPermissionsFile is the UI's copy of the permission list, which the token form shows.
const uiPermissionsFile = "../ui/src/api/permissions.ts"

// uiPermission matches one entry of PERMISSIONS in the UI: `{name: 'x', area: 'y', write: true},`.
var uiPermission = regexp.MustCompile(`\{name: '(\w+)', area: '(\w+)', write: (true|false)\}`)

// TestUIPermissionsMatch fails when the UI's permission list differs from Permissions in name, area,
// kind or order, so the token form offers exactly what the server checks.
func TestUIPermissionsMatch(t *testing.T) {

	src, err := os.ReadFile(uiPermissionsFile)
	require.NoError(t, err)

	matches := uiPermission.FindAllStringSubmatch(string(src), -1)
	ui := make([]PermissionInfo, 0, len(matches))
	for _, m := range matches {
		ui = append(ui, PermissionInfo{Name: Permission(m[1]), Area: AccessArea(m[2]), Write: m[3] == "true"})
	}

	assert.Equal(t, Permissions, ui)
}
