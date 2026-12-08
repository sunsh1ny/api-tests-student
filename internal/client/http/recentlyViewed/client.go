package recentlyViewed

import (
	"net/http"
	"testing"

	"api-tests-template/internal/constants/path"
	apiRunner "api-tests-template/internal/helpers/api-runner"
)

func List(t *testing.T, token string) *http.Response {
	t.Helper()
	return apiRunner.GetRunner().Auth(token).Create().Get(path.RecentlyViewedPath).
		Expect(t).End().Response
}

func Record(t *testing.T, token, adID string) *http.Response {
	t.Helper()
	return apiRunner.GetRunner().Auth(token).Create().Post(path.RecentlyViewedPath).
		JSON(map[string]string{"advertisement_id": adID}).
		Expect(t).End().Response
}

func Clear(t *testing.T, token string) *http.Response {
	t.Helper()
	return apiRunner.GetRunner().Auth(token).Create().Delete(path.RecentlyViewedPath).
		Expect(t).End().Response
}
