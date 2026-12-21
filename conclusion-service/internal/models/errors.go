package models

import "errors"

var (
	ErrInvalidInspectionID    = errors.New("invalid inspection id")
	ErrInspectionNotCompleted = errors.New("inspection is not completed")
	ErrIncompleteChecks       = errors.New("inspection checks are incomplete")
	ErrConclusionNotFound     = errors.New("conclusion not found")
	ErrInspectionNotFound     = errors.New("inspection not found")
	ErrInspectionUnavailable  = errors.New("inspection service unavailable")
	ErrInspectionTimeout      = errors.New("inspection service timeout")
)
