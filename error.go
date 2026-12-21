package main

import "errors"

var (
	ErrGenerationFailed   = errors.New("failed to generate pairs")
	ErrTooFewParticipants = errors.New("too few participants")
	ErrDuplicateID        = errors.New("duplicate participant ID")
)
