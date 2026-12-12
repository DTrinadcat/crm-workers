package handler_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/DTrinadcat/crm-workers/handler"
	"github.com/DTrinadcat/crm-workers/store"
	"github.com/google/uuid"
)

func routeData(data any, response *httptest.ResponseRecorder, address string, mux http.Handler, method string) error {
	b, err := json.Marshal(data)

	if err != nil {
		return err
	}

	request := httptest.NewRequest(method, address, bytes.NewReader(b))
	request.Header.Set("Content-Type", "application/json")
	mux.ServeHTTP(response, request)

	return nil
}

func routePathValue(response *httptest.ResponseRecorder, address string, mux http.Handler, method string) {

	request := httptest.NewRequest(method, address, nil)
	mux.ServeHTTP(response, request)

}

func TestHandler(t *testing.T) {

	t.Run("check get worker route (POST + GET /worker/)", func(t *testing.T) {

		s := store.NewMemoryStore()

		serverRouter := handler.NewRouter(s)

		userId := uuid.New()

		workers := []store.Worker{{
			ID:               userId,
			Name:             "John",
			Surname:          "Smith",
			Role:             "GO Developer",
			Office:           "New York, Fifth Avenue, 3",
			Number:           "+13131311313",
			AdditionalNumber: "+13009403999",
			Email:            "john.smith@example.com",
			Address:          "New York, Van Buren, 13, 90",
			IsAdmin:          true,
			Salary:           100_000},
			{
				ID:               uuid.New(),
				Name:             "Elena",
				Surname:          "Smirnova",
				Role:             "Frontend Lead",
				Office:           "Moscow, Tverskaya, 12",
				Number:           "+79001112233",
				AdditionalNumber: "+79004445566",
				Email:            "elena.smirnova@example.com",
				Address:          "Moscow, Arbat 24, 15",
				IsAdmin:          false,
				Salary:           150_000,
			},
		}

		workerUpdated := workers[0]
		workerUpdated.Name = "Mark"
		workerUpdated.Surname = "Renton"

		// Dummy Post
		if err := routeData(workers[1], httptest.NewRecorder(), "/worker", serverRouter, http.MethodPost); err != nil {
			t.Fatal(err)
		}

		// Target Post
		if err := routeData(workers[0], httptest.NewRecorder(), "/worker", serverRouter, http.MethodPost); err != nil {
			t.Fatal(err)
		}

		// Target Get
		res := httptest.NewRecorder()
		routePathValue(res, fmt.Sprintf("/worker/%s", userId), serverRouter, http.MethodGet)

		var got store.Worker

		json.Unmarshal(res.Body.Bytes(), &got)

		want := workers[0]

		if want != got {
			t.Errorf("want: %+v | got %+v", want, got)
		}

		// PUT

		res = httptest.NewRecorder()

		routeData(workerUpdated, res, "/worker", serverRouter, http.MethodPut)

		if res.Code != 204 {
			t.Fatal("Something wrong with Put Method")
		}

		// GET updated

		res = httptest.NewRecorder()
		routePathValue(res, fmt.Sprintf("/worker/%s", userId), serverRouter, http.MethodGet)

		json.Unmarshal(res.Body.Bytes(), &got)

		want = workerUpdated

		if want != got {
			t.Errorf("want: %+v | got %+v", want, got)
		}

		// DELETE

		res = httptest.NewRecorder()
		routePathValue(res, fmt.Sprintf("/worker/%s", userId), serverRouter, http.MethodDelete)

		if res.Code != 204 {
			t.Fatal("DELETE error, code:", res.Code)
		}

		// GET Deleted

		res = httptest.NewRecorder()
		routePathValue(res, fmt.Sprintf("/worker/%s", userId), serverRouter, http.MethodGet)

		if res.Code != 404 {
			t.Fatal("GET Deleted error, code:", res.Code, "| want: 404")
		}

	})

}
