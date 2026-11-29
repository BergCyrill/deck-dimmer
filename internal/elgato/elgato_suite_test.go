package elgato_test

import (
	"testing"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func TestElgato(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "Elgato Suite")
}
