package dimmer_test

import (
	"testing"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func TestDimmer(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "Dimmer Suite")
}
