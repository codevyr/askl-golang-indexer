package parser

import (
	"errors"
	"fmt"

	"github.com/planetA/askl-golang-indexer/pkg/logging"
)

// ParsingStage runs one stage's items: packages, and the files and imported
// packages they hand back through Parse.
//
// ITEMS RUN ONE AT A TIME, IN THE ORDER THEY WERE HANDED IN.  The index
// assigns every id -- object, symbol, instance -- and appends every row in the
// order its producers call it, so the order items run in IS the order of the
// written index.  A worker pool made that order whatever the scheduler chose,
// and one tree indexed to a different file each run.  Parallel workers bought
// little to begin with: every call into the index takes its one lock, and on
// kueue the whole parse took 2.5 s with 16 workers against 3.2 s with one,
// next to 1.5 s for go/packages to load the tree (2026-12-15).
//
// The queue is breadth-first: an item's files and imports run after every
// item handed in before them.
type ParsingStage struct {
	StageName        string
	StageConstructor ParserConstructor
	parsedPackaged   map[string]bool
	parser           *Parser
	queue            []Parsable
	errs             []error
}

func NewParsingStage(parser *Parser, name string, constructor ParserConstructor) *ParsingStage {
	return &ParsingStage{
		StageName:        name,
		StageConstructor: constructor,
		parsedPackaged:   make(map[string]bool),
		parser:           parser,
	}
}

// Parse enqueues an item; Wait runs it.  An item whose id has been enqueued
// before is dropped here, so the first of two is the one that runs.
func (s *ParsingStage) Parse(item Parsable) error {
	if id, ok := item.GetId(); ok {
		if s.parsedPackaged[id] {
			return nil
		}
		s.parsedPackaged[id] = true
	}
	s.queue = append(s.queue, item)
	return nil
}

// Wait runs every queued item, including those the running ones enqueue, and
// reports the failures of all of them: one item failing does not stop the
// others.
func (s *ParsingStage) Wait() error {
	for len(s.queue) > 0 {
		item := s.queue[0]
		s.queue[0] = nil
		s.queue = s.queue[1:]
		if err := item.Parse(s); err != nil {
			logging.Errorf("Error parsing item: %v", err)
			s.errs = append(s.errs, fmt.Errorf("failed to parse: %w", err))
		}
	}

	if len(s.errs) == 0 {
		return nil
	}
	err := fmt.Errorf("parsing stage %s failed: %w", s.StageName, errors.Join(s.errs...))
	s.errs = nil
	return err
}

func (s *ParsingStage) Close() error {
	s.queue = nil
	return nil
}
