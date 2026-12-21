package feature_test

import (
	"testing"

	"app/tests"
)

func TestHomePointsAtTheAdminSPA(t *testing.T) {
	client := tests.New(t)

	client.Get("/").AssertOK().AssertJSONPath("service", "callcap")
}
