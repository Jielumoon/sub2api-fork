//go:build unit

package service

import (
	"context"
	"testing"

	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	"github.com/stretchr/testify/require"
)

func TestCRSSyncProxyUsernameTemplate(t *testing.T) {
	for _, tt := range []struct {
		name, username, password string
		wantError                bool
	}{
		{name: "模板缺少密码", username: "Default.{account_id}", wantError: true},
		{name: "模板带密码", username: "Default.{account_id}", password: "token"},
		{name: "无认证代理"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			repo := &creatingProxyRepoStub{proxyRepoStub: &proxyRepoStub{}}
			svc := &CRSSyncService{proxyRepo: repo}
			cached := []Proxy{}
			id, err := svc.mapOrCreateProxy(context.Background(), true, &cached, &crsProxy{
				Protocol: "http", Host: "proxy.example", Port: 8080, Username: tt.username, Password: tt.password,
			}, "crs-proxy")
			if tt.wantError {
				require.Equal(t, "PROXY_TEMPLATE_PASSWORD_REQUIRED", infraerrors.Reason(err))
				require.Nil(t, id)
				require.Nil(t, repo.created)
				require.Empty(t, cached)
				return
			}
			require.NoError(t, err)
			require.NotNil(t, id)
			require.NotNil(t, repo.created)
			require.Equal(t, tt.username, repo.created.Username)
			require.Equal(t, tt.password, repo.created.Password)
			require.Len(t, cached, 1)
		})
	}
}
