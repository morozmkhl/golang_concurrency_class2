package main

import (
	"fmt"
	"time"
)

// Задержка «тяжёлой» работы на один элемент (имитация сети/БД).
const jobWorkDuration = 10 * time.Millisecond

type JobKind int

const (
	KindFetch JobKind = iota
	KindParse
	KindStore
	KindReport
)

type JobSpec struct {
	Kind JobKind
	ID   int
}

type SimulatedJob interface {
	Run() string
}

type jobFetch struct{ id int }

func (j jobFetch) Run() string {
	time.Sleep(jobWorkDuration)
	return fmt.Sprintf("fetch:%d", j.id)
}

type jobParse struct{ id int }

func (j jobParse) Run() string {
	time.Sleep(jobWorkDuration)
	return fmt.Sprintf("parse:%d", j.id)
}

type jobStore struct{ id int }

func (j jobStore) Run() string {
	time.Sleep(jobWorkDuration)
	return fmt.Sprintf("store:%d", j.id)
}

type jobReport struct{ id int }

func (j jobReport) Run() string {
	time.Sleep(jobWorkDuration)
	return fmt.Sprintf("report:%d", j.id)
}

// JobFromSpec строит джобу по спецификации. Существующие типы выше не менять — только добавлять.
func JobFromSpec(s JobSpec) SimulatedJob {
	switch s.Kind {
	case KindFetch:
		return jobFetch{id: s.ID}
	case KindParse:
		return jobParse{id: s.ID}
	case KindStore:
		return jobStore{id: s.ID}
	case KindReport:
		return jobReport{id: s.ID}
	default:
		panic(fmt.Sprintf("unknown JobKind: %d", s.Kind))
	}
}
