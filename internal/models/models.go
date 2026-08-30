package models

type Reminder struct {
	ID       string `json:"id"`
	Title    string `json:"title"`
	Time     string `json:"time"`
	Date     string `json:"date"`
	Category string `json:"category"`
	Status   string `json:"status"`
	Priority bool   `json:"priority"`
}

type Project struct {
	ID       string `json:"id"`
	Title    string `json:"title"`
	Category string `json:"category"`
	Progress int    `json:"progress"`
	Subtitle string `json:"subtitle"`
	Status   string `json:"status"`
}

type RecordItem struct {
	ID       string `json:"id"`
	Title    string `json:"title"`
	Subtitle string `json:"subtitle"`
	Category string `json:"category"`
	Type     string `json:"type"`
	Date     string `json:"date"`
}

type ActivityLog struct {
	ID        string `json:"id"`
	Action    string `json:"action"`
	Target    string `json:"target"`
	Timestamp string `json:"timestamp"`
}

type OnTimeVsMissed struct {
	OnTime int `json:"onTime"`
	Missed int `json:"missed"`
}

type StatsData struct {
	TasksCompleted  int            `json:"tasksCompleted"`
	SuccessRate     int            `json:"successRate"`
	HoursLogged     int            `json:"hoursLogged"`
	ActiveProjects  int            `json:"activeProjects"`
	WeeklyWork      []int          `json:"weeklyWork"`
	OnTimeVsMissed  OnTimeVsMissed `json:"onTimeVsMissed"`
}

type DashboardData struct {
	PriorityTask   *Reminder     `json:"priorityTask"`
	ActiveProjects []Project     `json:"activeProjects"`
	UpcomingTasks  []Reminder    `json:"upcomingTasks"`
	ActivityLogs   []ActivityLog `json:"activityLogs"`
	TaskStatusCounts map[string]int `json:"taskStatusCounts"`
}
