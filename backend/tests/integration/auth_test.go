//go:build integration

package integration

import (
	"bytes"
	"encoding/json"
	"net/http"
	"testing"

	"github.com/stellar/go/strkey"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAuthRegisterLoginProfileAndLogout(t *testing.T) {
	env := NewIntegrationEnv(t)
	defer env.Cleanup()

	stellarAddr := strkey.MustEncode(strkey.VersionByteAccountID, bytes.Repeat([]byte{9}, 32))

	// 1. Register user
	wReg := env.DoRequest(t, http.MethodPost, "/api/v1/auth/register", map[string]interface{}{
		"stellar_address": stellarAddr,
		"email":           "auth_user@example.com",
		"username":        "auth_user",
		"password":        "StrongPass123!",
	}, "")
	require.Equal(t, http.StatusCreated, wReg.Code, wReg.Body.String())

	// 2. Login
	wLogin := env.DoRequest(t, http.MethodPost, "/api/v1/auth/login", map[string]interface{}{
		"email":    "auth_user@example.com",
		"password": "StrongPass123!",
	}, "")
	require.Equal(t, http.StatusOK, wLogin.Code, wLogin.Body.String())

	var loginBody map[string]interface{}
	require.NoError(t, json.Unmarshal(wLogin.Body.Bytes(), &loginBody))
	accessToken, ok := loginBody["access_token"].(string)
	require.True(t, ok)
	require.NotEmpty(t, accessToken)

	// 3. Unauthenticated access to protected route is rejected
	wUnauth := env.DoRequest(t, http.MethodGet, "/api/v1/profile", nil, "")
	assert.Equal(t, http.StatusUnauthorized, wUnauth.Code)

	// 4. Authenticated access to profile succeeds
	wProfile := env.DoRequest(t, http.MethodGet, "/api/v1/profile", nil, accessToken)
	assert.Equal(t, http.StatusOK, wProfile.Code, wProfile.Body.String())

	// 5. Logout
	wLogout := env.DoRequest(t, http.MethodPost, "/api/v1/logout", nil, accessToken)
	assert.Equal(t, http.StatusOK, wLogout.Code, wLogout.Body.String())
}
