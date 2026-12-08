package recentlyViewed

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"

	"api-tests-template/internal/client/http/recentlyViewed"
	apiResponse "api-tests-template/internal/helpers/api-response"
	"api-tests-template/internal/managers/advertisements/models"
	"api-tests-template/tests/fixtures"
)

const historyLimit = 5

func TestRecentlyViewedKeepsFiveLatestAvailableAds(t *testing.T) {
	owner, viewer := testAccounts(t)
	useEmptyHistory(t, viewer)

	createdIDs := make([]string, historyLimit+1)
	for i := range createdIDs {
		createdIDs[i] = fixtures.NewAd(t, owner).ID
	}

	// Смотрим в обратном порядке, чтобы отличить время просмотра от времени публикации.
	for i := len(createdIDs) - 1; i > 0; i-- {
		recordView(t, viewer, createdIDs[i])
	}
	require.Equal(t, createdIDs[1:], historyIDs(t, viewer),
		"Первые пять объявлений должны быть отсортированы от нового просмотра к старому")

	recordView(t, viewer, createdIDs[0])
	require.Equal(t, createdIDs[:historyLimit], historyIDs(t, viewer),
		"Шестой просмотр должен вытеснить самый старый из истории")
}

func TestRecentlyViewedRepeatMovesAdvertisementToFront(t *testing.T) {
	owner, viewer := testAccounts(t)
	useEmptyHistory(t, viewer)

	first := fixtures.NewAd(t, owner)
	second := fixtures.NewAd(t, owner)
	recordView(t, viewer, first.ID)
	recordView(t, viewer, second.ID)
	require.Equal(t, []string{second.ID, first.ID}, historyIDs(t, viewer))

	recordView(t, viewer, first.ID)
	history := historyIDs(t, viewer)
	require.Contains(t, history, second.ID, "Другой просмотр должен остаться в истории")
	require.Equal(t, first.ID, history[0], "Повторно просмотренное объявление должно стать первым")
}

func TestRecentlyViewedDoesNotBackfillAfterDeletion(t *testing.T) {
	owner, viewer := testAccounts(t)
	useEmptyHistory(t, viewer)

	newestFirst := make([]string, historyLimit+1)
	var latest *fixtures.Ad
	for i := historyLimit; i >= 0; i-- {
		latest = fixtures.NewAd(t, owner)
		recordView(t, viewer, latest.ID)
		newestFirst[i] = latest.ID
	}
	require.Equal(t, newestFirst[:historyLimit], historyIDs(t, viewer))

	latest.Delete(t)
	require.Equal(t, newestFirst[1:historyLimit], historyIDs(t, viewer),
		"После удаления должны остаться четыре объявления, без возврата старого просмотра")
}

func TestRecentlyViewedClearAffectsOnlyCurrentUser(t *testing.T) {
	owner, viewer := testAccounts(t)
	useEmptyHistory(t, owner)
	useEmptyHistory(t, viewer)

	ad := fixtures.NewAd(t, owner)
	viewersAd := fixtures.NewAd(t, viewer)
	recordView(t, viewer, ad.ID)
	recordView(t, owner, viewersAd.ID)
	require.Equal(t, []string{ad.ID}, historyIDs(t, viewer))
	require.Equal(t, []string{viewersAd.ID}, historyIDs(t, owner))

	clearHistory(t, viewer)
	require.Empty(t, historyIDs(t, viewer), "После очистки история должна быть пустой")
	require.Equal(t, []string{viewersAd.ID}, historyIDs(t, owner),
		"Очистка не должна менять историю другого аккаунта")
}

func TestRecentlyViewedRejectsMalformedAdvertisementID(t *testing.T) {
	viewer := fixtures.Login(t, true).Token
	useEmptyHistory(t, viewer)

	response := recentlyViewed.Record(t, viewer, "not-a-uuid")
	assertError(t, response, http.StatusBadRequest)
	require.Empty(t, historyIDs(t, viewer), "Некорректный ID не должен попадать в историю")
}

func TestRecentlyViewedRequiresAuthorization(t *testing.T) {
	fixtures.LoadEnv()

	t.Run("GET", func(t *testing.T) {
		assertError(t, recentlyViewed.List(t, ""), http.StatusUnauthorized)
	})
	t.Run("POST", func(t *testing.T) {
		assertError(t, recentlyViewed.Record(t, "", "4da59550-7a8a-45f2-889c-9a46eaf4e14b"), http.StatusUnauthorized)
	})
	t.Run("DELETE", func(t *testing.T) {
		assertError(t, recentlyViewed.Clear(t, ""), http.StatusUnauthorized)
	})
}

func testAccounts(t *testing.T) (owner, viewer string) {
	t.Helper()
	first, second := fixtures.Login(t, false), fixtures.Login(t, true)
	require.NotEqual(t, first.User.Id, second.User.Id, "Нужны два отдельных тестовых аккаунта")
	return first.Token, second.Token
}

func useEmptyHistory(t *testing.T, token string) {
	t.Helper()
	require.Empty(t, historyIDs(t, token), "Используйте выделенный тестовый аккаунт с пустой историей")
	t.Cleanup(func() { clearHistory(t, token) })
}

func historyIDs(t *testing.T, token string) []string {
	t.Helper()
	history := apiResponse.Decode[struct {
		Items []models.Advertisement `json:"items"`
	}](t, recentlyViewed.List(t, token), http.StatusOK)
	require.NotNil(t, history.Items, "GET /recently-viewed должен вернуть массив items")

	ids := make([]string, 0, len(history.Items))
	for _, ad := range history.Items {
		require.NotEmpty(t, ad.ID, "У объявления в истории отсутствует id")
		ids = append(ids, ad.ID)
	}
	return ids
}

func recordView(t *testing.T, token, adID string) {
	t.Helper()
	response := recentlyViewed.Record(t, token, adID)
	defer apiResponse.Close(t, response)
	apiResponse.CheckStatus(t, response, http.StatusNoContent)
}

func clearHistory(t *testing.T, token string) {
	t.Helper()
	response := recentlyViewed.Clear(t, token)
	defer apiResponse.Close(t, response)
	apiResponse.CheckStatus(t, response, http.StatusNoContent)
}

func assertError(t *testing.T, response *http.Response, status int) {
	t.Helper()
	result := apiResponse.Decode[apiResponse.Error](t, response, status)
	require.NotEmpty(t, result.Code, "В ответе отсутствует код ошибки")
	require.NotEmpty(t, result.Message, "В ответе отсутствует сообщение об ошибке")
}
