package models

type Reminder struct {
	ID           string `json:"id"`
	TaskId       string `json:"taskId"`
	ReminderTime string `json:"reminderTime"`
	Type         string `json:"type"`
	IsEnabled    string `json:"isEnabled"`
	List         string `json:"list,omitempty"`
	Title        string `json:"title,omitempty"`
	Category     string `json:"category,omitempty"`
	ProjectID    string `json:"projectId,omitempty"`
	Status       string `json:"status,omitempty"`
	OwnerUserID  string `json:"-"`
	OwnerEmail   string `json:"-"`
}

type Task struct {
	ID        string `json:"id"`
	Title     string `json:"title"`
	Category  string `json:"category,omitempty"`
	ProjectId string `json:"projectId,omitempty"`
	Status    string `json:"status,omitempty"`
	DueDate   string `json:"dueDate,omitempty"`
}

type Category struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Color       string `json:"color"`
	Icon        string `json:"icon,omitempty"`
	Icons       string `json:"icons,omitempty"`
	Description string `json:"description,omitempty"`
}

type ProgressEntry struct {
	ID          string   `json:"id"`
	Date        string   `json:"date"`
	Time        string   `json:"time"`
	Note        string   `json:"note"`
	Percent     *int     `json:"percent,omitempty"`
	Attachments []string `json:"attachments,omitempty"`
}

type Project struct {
	ID              string          `json:"id"`
	Title           string          `json:"title"`
	Category        string          `json:"category"`
	Progress        int             `json:"progress"`
	ProgressEntries []ProgressEntry `json:"progressEntries"`
	Subtitle        string          `json:"subtitle"`
	Status          string          `json:"status"`
	StartDate       string          `json:"startDate"`
	TargetDate      string          `json:"targetDate"`
	CompletedDate   string          `json:"completedDate,omitempty"`
	Thumbnail       string          `json:"thumbnail"`
	Docs            []string        `json:"docs"`
}

type AppwriteProject struct {
	ID            string   `json:"$id,omitempty"`
	Name          string   `json:"name"`
	Description   string   `json:"description"`
	CategoryID    string   `json:"categoryId"`
	Status        string   `json:"status"`
	Progress      string   `json:"progress"`
	StartDate     string   `json:"startDate"`
	TargetDate    string   `json:"targetDate"`
	CompletedDate string   `json:"completedDate"`
	Thumbnail     string   `json:"thumbnail"`
	Docs          []string `json:"docs"`
}

type RecordEntry struct {
	ID          string   `json:"id"`
	Date        string   `json:"date,omitempty"`
	Time        string   `json:"time,omitempty"`
	Note        string   `json:"note"`
	Attachments []string `json:"attachments,omitempty"`
	Reactions   []string `json:"reactions,omitempty"`
}

type RecordReflection struct {
	MistakesFaced string `json:"mistakesFaced,omitempty"`
	HowToLevelUp  string `json:"howToLevelUp,omitempty"`
}

type RecordContent struct {
	SourceProjectID string            `json:"sourceProjectId,omitempty"`
	StartDate       string            `json:"startDate,omitempty"`
	TargetDate      string            `json:"targetDate,omitempty"`
	CompletedDate   string            `json:"completedDate,omitempty"`
	Entries         []RecordEntry     `json:"entries"`
	Reflection      *RecordReflection `json:"reflection,omitempty"`
	Docs            []string          `json:"docs,omitempty"`
}

type RecordItem struct {
	ID              string            `json:"id"`
	Title           string            `json:"title"`
	Subtitle        string            `json:"subtitle"`
	Description     string            `json:"description"`
	Category        string            `json:"category"`
	CategoryID      string            `json:"categoryId"`
	Type            string            `json:"type,omitempty"`
	Thumbnail       string            `json:"thumbnail,omitempty"`
	Date            string            `json:"date"`
	Status          string            `json:"status,omitempty"`
	Content         string            `json:"content,omitempty"`
	Entries         []RecordEntry     `json:"entries"`
	Reflection      *RecordReflection `json:"reflection,omitempty"`
	SourceProjectID string            `json:"sourceProjectId,omitempty"`
	StartDate       string            `json:"startDate,omitempty"`
	TargetDate      string            `json:"targetDate,omitempty"`
	CompletedDate   string            `json:"completedDate,omitempty"`
	Docs            []string          `json:"docs"`
}

type AppwriteRecord struct {
	ID          string   `json:"$id,omitempty"`
	Title       string   `json:"title"`
	Description string   `json:"description"`
	CategoryID  string   `json:"categoryId"`
	Type        string   `json:"type"`
	Thumbnail   string   `json:"thumbnail"`
	Date        string   `json:"date"`
	Status      string   `json:"status"`
	Content     string   `json:"content"`
	Docs        []string `json:"docs"`
}

type ActivityLog struct {
	ID       string `json:"id"`
	Action   string `json:"action"`
	Label    string `json:"label"`
	Status   string `json:"status"`
	Date     string `json:"date,omitempty"`
	Kind     string `json:"kind,omitempty"`
	TargetID string `json:"targetId,omitempty"`
}

type OnTimeVsMissed struct {
	OnTime      int `json:"onTime"`
	Missed      int `json:"missed"`
	OnTimeCount int `json:"onTimeCount"`
	MissedCount int `json:"missedCount"`
}

type MilestoneStat struct {
	ID       string `json:"id"`
	Title    string `json:"title"`
	Category string `json:"category"`
	Date     string `json:"date"`
	Kind     string `json:"kind"`
	Status   string `json:"status"`
}

type StatsData struct {
	TasksCompleted    int             `json:"tasksCompleted"`
	CompletedThisWeek int             `json:"completedThisWeek"`
	SuccessRate       int             `json:"successRate"`
	HoursLogged       int             `json:"hoursLogged"`
	LogsThisWeek      int             `json:"logsThisWeek"`
	TotalLogs         int             `json:"totalLogs"`
	ActiveProjects    int             `json:"activeProjects"`
	ActiveReminders   int             `json:"activeReminders"`
	WeeklyWork        []int           `json:"weeklyWork"`
	WeeklyLabels      []string        `json:"weeklyLabels"`
	OnTimeVsMissed    OnTimeVsMissed  `json:"onTimeVsMissed"`
	NextMilestones    []MilestoneStat `json:"nextMilestones"`
}

type DashboardStats struct {
	Todo       int `json:"todo"`
	InProgress int `json:"inProgress"`
	Waiting    int `json:"waiting"`
}

type DashboardData struct {
	PriorityTasks  []Reminder    `json:"priorityTasks"`
	ActiveProjects []Project     `json:"activeProjects"`
	UpcomingTasks  []Reminder    `json:"upcomingTasks"`
	RecentActivity []ActivityLog `json:"recentActivity"`
	Stats          DashboardStats `json:"stats"`
}

// Plans
type PlanStep struct {
	ID        string `json:"id"`
	Title     string `json:"title"`
	Date      string `json:"date"`
	Time      string `json:"time,omitempty"`
	Completed bool   `json:"completed"`
	Notes     string `json:"notes,omitempty"`
}

type PlanStepsPayload struct {
	ProjectID string     `json:"projectId,omitempty"`
	Steps     []PlanStep `json:"steps"`
}

type Plan struct {
	ID          string     `json:"id"`
	Title       string     `json:"title"`
	Description string     `json:"description"`
	Category    string     `json:"category"`
	CategoryID  string     `json:"categoryId"`
	ProjectID   string     `json:"projectId,omitempty"`
	TargetDate  string     `json:"targetDate,omitempty"`
	Priority    string     `json:"priority"`
	Status      string     `json:"status"`
	Steps       []PlanStep `json:"steps"`
	OwnerUserID string     `json:"-"`
	OwnerEmail  string     `json:"-"`
}

type AppwritePlan struct {
	ID          string `json:"$id,omitempty"`
	Title       string `json:"title"`
	Description string `json:"description"`
	CategoryID  string `json:"categoryId"`
	TargetDate  string `json:"targetDate"`
	Priority    string `json:"priority"`
	Status      string `json:"status"`
	Steps       string `json:"steps"`
}

// Notes
type NotePayload struct {
	Title      string   `json:"title"`
	Content    string   `json:"content"`
	IsPersonal bool     `json:"isPersonal"`
	Pinned     bool     `json:"pinned,omitempty"`
	Docs       []string `json:"docs,omitempty"`
}

type NoteItem struct {
	ID         string   `json:"id"`
	Title      string   `json:"title"`
	Content    string   `json:"content"`
	Category   string   `json:"category"`
	CategoryID string   `json:"categoryId"`
	IsPersonal bool     `json:"isPersonal"`
	Pinned     bool     `json:"pinned,omitempty"`
	Date       string   `json:"date"`
	Docs       []string `json:"docs"`
	RawNotes   string   `json:"notes,omitempty"`
}

type AppwriteNote struct {
	ID         string `json:"$id,omitempty"`
	CategoryID string `json:"category_id"`
	Date       string `json:"date"`
	Notes      string `json:"notes"`
}

// Ideas
type IdeaPayload struct {
	Title   string   `json:"title"`
	Content string   `json:"content"`
	Stage   string   `json:"stage,omitempty"`
	Pinned  bool     `json:"pinned,omitempty"`
	Docs    []string `json:"docs,omitempty"`
}

type IdeaItem struct {
	ID         string   `json:"id"`
	Title      string   `json:"title"`
	Content    string   `json:"content"`
	Stage      string   `json:"stage,omitempty"`
	Pinned     bool     `json:"pinned,omitempty"`
	Category   string   `json:"category"`
	CategoryID string   `json:"categoryId"`
	Thumbnail  string   `json:"thumbnail,omitempty"`
	Date       string   `json:"date"`
	Docs       []string `json:"docs"`
	RawIdea    string   `json:"idea,omitempty"`
}

type AppwriteIdea struct {
	ID         string `json:"$id,omitempty"`
	CategoryID string `json:"category_id"`
	Thumbnail  string `json:"thumbnail"`
	Idea       string `json:"idea"`
	Date       string `json:"date"`
	Docs       string `json:"docs"`
}

// Alarms
type DueAlarm struct {
	ID            string `json:"id"`
	Source        string `json:"source"` // "reminder" | "planStep" | "project"
	SourceID      string `json:"sourceId"`
	ParentID      string `json:"parentId,omitempty"`
	Title         string `json:"title"`
	ScheduleLabel string `json:"scheduleLabel"`
	DueAt         string `json:"dueAt"`
	Category      string `json:"category,omitempty"`
	IsRecurring   bool   `json:"isRecurring"`
	OwnerUserID   string `json:"-"`
	OwnerEmail    string `json:"-"`
}
