package idutil

import (
	"github.com/google/uuid"
)

func Uuidv7() string {
	id, _ := uuid.NewV7()
	return id.String()
}
