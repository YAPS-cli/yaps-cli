package basepath

import (
	"log"
	"testing"

	"github.com/stretchr/testify/assert"
)

func Test(t *testing.T) {
	path, err := RootFolder()
	assert.NoError(t, err)
	log.Println(path)
}
