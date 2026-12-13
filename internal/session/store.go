package session

import (
	"sync"
	"time"
)

type Step string

const (
	StepNone               Step = ""
	StepLogin              Step = "login"
	StepPassword           Step = "password"
	StepSubmitComment      Step = "submit_comment"
	StepRejectionComment   Step = "rejection_comment"
	StepTaskTitle          Step = "task_title"
	StepTaskDescription    Step = "task_description"
	StepTaskPoints         Step = "task_points"
	StepSeasonTitle        Step = "season_title"
	StepSeasonStartsAt     Step = "season_starts_at"
	StepSeasonEndsAt       Step = "season_ends_at"
	StepScheduleDates      Step = "schedule_dates"
	StepScheduleQuota      Step = "schedule_quota"
	StepChildLogin         Step = "child_login"
	StepChildDisplayName   Step = "child_display_name"
	StepChildPassword      Step = "child_password"
	StepProductTitle       Step = "product_title"
	StepProductDescription Step = "product_description"
	StepProductCategory    Step = "product_category"
	StepProductPrice       Step = "product_price"
)

type TaskDraft struct {
	Title       string
	Description string
	Points      int64
}

type SeasonDraft struct {
	Title    string
	StartsAt string
	EndsAt   string
}

type SeasonTaskDraft struct {
	SeasonID          string
	TaskID            string
	ParticipationMode string
	ScheduleType      string
	Dates             []string
	Count             int64
}

type ChildDraft struct {
	Login       string
	DisplayName string
}

type ProductDraft struct {
	Title       string
	Description string
	Category    string
	Price       int64
}

type Session struct {
	Token           string
	ExpiresAt       time.Time
	Role            string
	Login           string
	Step            Step
	PendingID       string
	PendingDate     string
	TaskDraft       TaskDraft
	SeasonDraft     SeasonDraft
	SeasonTaskDraft SeasonTaskDraft
	ChildDraft      ChildDraft
	ProductDraft    ProductDraft
}

func (s Session) Authorized(now time.Time) bool {
	return s.Token != "" && now.Before(s.ExpiresAt)
}

func (s Session) ResetFlow() Session {
	s.Step = StepNone
	s.Login = ""
	s.PendingID = ""
	s.PendingDate = ""
	s.TaskDraft = TaskDraft{}
	s.SeasonDraft = SeasonDraft{}
	s.SeasonTaskDraft = SeasonTaskDraft{}
	s.ChildDraft = ChildDraft{}
	s.ProductDraft = ProductDraft{}
	return s
}

type Store interface {
	Get(userID int64) (Session, bool)
	Set(userID int64, session Session)
	Delete(userID int64)
}

type MemoryStore struct {
	mu       sync.RWMutex
	sessions map[int64]Session
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{sessions: make(map[int64]Session)}
}

func (s *MemoryStore) Get(userID int64) (Session, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	value, ok := s.sessions[userID]
	return value, ok
}

func (s *MemoryStore) Set(userID int64, session Session) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.sessions[userID] = session
}

func (s *MemoryStore) Delete(userID int64) {
	s.mu.Lock()
	defer s.mu.Unlock()

	delete(s.sessions, userID)
}
