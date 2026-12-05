package feature_test

import (
	"testing"

	laravel "go.laravel.com"

	"app/tests"
)

func TestTheAPIReportsTheApplicationAndLaravelVersions(t *testing.T) {
	client := tests.New(t)

	client.GetJSON("/api/version").AssertOK().AssertJSON(map[string]string{
		"gomenu":  "dev",
		"laravel": laravel.Version,
	})
}

func TestTheVersionCommandReportsTheApplicationAndLaravelVersions(t *testing.T) {
	client := tests.New(t)

	client.Command("version").
		AssertSuccessful().
		AssertOutputContains("GoMenu dev (Laravel for Go " + laravel.Version + ")")
}
