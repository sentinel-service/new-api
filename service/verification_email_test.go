package service

import (
	"testing"

	"github.com/QuantumNous/new-api/common"
	"github.com/stretchr/testify/assert"
)

func TestVerificationEmail(t *testing.T) {
	original := common.SystemName
	common.SystemName = `Example <service>`
	t.Cleanup(func() { common.SystemName = original })

	subject, body := VerificationEmail("012345", 10, "Verify your address.", "Never share your code.")
	assert.Equal(t, "Example <service> | Your verification code", subject)
	assert.Contains(t, body, "Example &lt;service&gt;")
	assert.Contains(t, body, "012345")
	assert.Contains(t, body, "10 minutes")
	assert.Contains(t, body, "Verify your address.")
	assert.Contains(t, body, "Never share your code.")
	assert.NotContains(t, body, "Example <service>")
}
