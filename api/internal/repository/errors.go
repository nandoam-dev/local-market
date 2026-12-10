package repository

import (
	"errors"
	"time"
)

const queryTimeout = 5 * time.Second

var ErrNotFound = errors.New("not found")