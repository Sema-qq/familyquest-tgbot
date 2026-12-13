package familyquest

import "time"

const (
	RoleParent = "parent"
	RoleChild  = "child"
)

type LoginRequest struct {
	Login    string `json:"login"`
	Password string `json:"password"`
}

type LoginResult struct {
	Token     string    `json:"token"`
	ExpiresAt time.Time `json:"expires_at"`
}

type Family struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Timezone string `json:"timezone"`
	OwnerID  string `json:"owner_id"`
	Role     string `json:"role"`
}

type FamilyMember struct {
	ID          string `json:"id"`
	UserID      string `json:"user_id"`
	Login       string `json:"login"`
	DisplayName string `json:"display_name"`
	Role        string `json:"role"`
}

type CreateFamilyMemberRequest struct {
	Login       string `json:"login"`
	Password    string `json:"password"`
	DisplayName string `json:"display_name"`
}

type Task struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Points      int64  `json:"points"`
}

type CreateTaskRequest struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	Points      int64  `json:"points"`
}

type Season struct {
	ID       string `json:"id"`
	Title    string `json:"title"`
	StartsAt string `json:"starts_at"`
	EndsAt   string `json:"ends_at"`
	Status   string `json:"status"`
}

type SeasonDetail struct {
	Season
	Tasks []SeasonTask `json:"tasks"`
}

type CreateSeasonRequest struct {
	Title    string `json:"title"`
	StartsAt string `json:"starts_at"`
	EndsAt   string `json:"ends_at"`
}

type AddSeasonTaskRequest struct {
	TaskID            string         `json:"task_id"`
	ParticipationMode string         `json:"participation_mode"`
	Schedule          SeasonSchedule `json:"schedule"`
}

type SeasonSchedule struct {
	Type  string   `json:"type"`
	Dates []string `json:"dates,omitempty"`
	Count int64    `json:"count,omitempty"`
}

type SeasonTask struct {
	ID                string           `json:"id"`
	TaskID            string           `json:"task_id"`
	Title             string           `json:"title"`
	Description       string           `json:"description"`
	Points            int64            `json:"points"`
	ParticipationMode string           `json:"participation_mode"`
	Slots             []SeasonTaskSlot `json:"slots"`
}

type SeasonTaskSlot struct {
	ID             string           `json:"id"`
	Position       int64            `json:"position"`
	AvailableFrom  string           `json:"available_from"`
	AvailableUntil string           `json:"available_until"`
	Completions    []TaskCompletion `json:"completions"`
}

type TaskCompletion struct {
	ID            string  `json:"id"`
	MemberID      string  `json:"member_id"`
	DisplayName   string  `json:"display_name"`
	SlotID        string  `json:"slot_id"`
	SeasonTaskID  string  `json:"season_task_id"`
	TaskTitle     string  `json:"task_title"`
	PerformedOn   string  `json:"performed_on"`
	Status        string  `json:"status"`
	Points        int64   `json:"points"`
	ChildComment  string  `json:"child_comment"`
	ParentComment string  `json:"parent_comment"`
	ReviewedBy    *string `json:"reviewed_by"`
	ReviewedAt    *string `json:"reviewed_at"`
}

type SubmitRequest struct {
	PerformedOn string `json:"performed_on"`
	Comment     string `json:"comment"`
}

type RejectRequest struct {
	Comment string `json:"comment"`
}

type SeasonResult struct {
	MemberID      string `json:"member_id"`
	DisplayName   string `json:"display_name"`
	ApprovedCount int64  `json:"approved_count"`
	Points        int64  `json:"points"`
}

type Wallet struct {
	ID               string `json:"id"`
	Balance          int64  `json:"balance"`
	ReservedBalance  int64  `json:"reserved_balance"`
	AvailableBalance int64  `json:"available_balance"`
}

type ShopProduct struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Category    string `json:"category"`
	Price       int64  `json:"price"`
	Active      bool   `json:"active"`
}

type CreateShopProductRequest struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	Category    string `json:"category"`
	Price       int64  `json:"price"`
}

type ProductSnapshot struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Category    string `json:"category"`
	Price       int64  `json:"price"`
}

type Purchase struct {
	ID           string          `json:"id"`
	MemberID     string          `json:"member_id"`
	Status       string          `json:"status"`
	Amount       int64           `json:"amount"`
	Product      ProductSnapshot `json:"product"`
	ProcessedBy  *string         `json:"processed_by"`
	ProcessingAt *time.Time      `json:"processing_at"`
	CompletedAt  *time.Time      `json:"completed_at"`
	CancelledAt  *time.Time      `json:"cancelled_at"`
	CreatedAt    time.Time       `json:"created_at"`
}
