package users_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"gitlab.com/alegent/welsh-academy/configurations"
	"gitlab.com/alegent/welsh-academy/users"
)

func TestNewUser(t *testing.T) {
	// db := database.SetupDatabase()
	// todo: create server from a function outside of the test
	// server := gin.Default()
	// server.POST("/users", NewUser)
	server := configurations.WelshServer()

	body := users.NewUserRequest{
		Username: "alegent",
		Password: "passwd",
	}

	marshalled, err := json.Marshal(body)

	if err != nil {
		t.Error("marshaling failed with err:", err)
	}

	req, err := http.NewRequest(http.MethodPost, "/users", bytes.NewBuffer(marshalled))

	if err != nil {
		t.Error("creating request failed with err:", err)
	}

	res := httptest.NewRecorder()
	server.ServeHTTP(res, req)

	if status := res.Result().StatusCode; status != http.StatusCreated {
		t.Errorf("expected status %d, got %d", http.StatusCreated, status)
	}

	var response users.UserResponse

	if err := json.Unmarshal(res.Body.Bytes(), &response); err != nil {
		t.Error("unmarshalling response failed with err:", err)
	}

	if response.Username != "alegent" {
		t.Errorf("expected username to be alegent, got %s", response.Username)
	}
	
    if response.Role != users.Basic {
		t.Errorf("expected role to be basic, got %s", response.Role)
	}
}
