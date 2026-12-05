package feature_test

import (
	"testing"

	"app/tests"
)

func TestTheViewerPageRenders(t *testing.T) {
	client := tests.New(t)

	client.Get("/").AssertOK().AssertInertia("Viewer/Index")
}
