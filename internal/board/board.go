// Package board owns work item data and board operations, independent of the UI.
package board

import "errors"

type Status string

const (
	ToDo       Status = "To Do"
	InProgress Status = "In Progress"
	InReview   Status = "In Review"
	Done       Status = "Done"
)

type Item struct {
	Key    string
	Title  string
	Body   string
	Labels []string
	Status Status
}

// Store is the boundary shared by the UI and future command handlers.
type Store interface {
	List() []Item
	Move(key string, status Status) error
}

type MemoryStore struct{ items []Item }

func NewMemoryStore() *MemoryStore { return &MemoryStore{items: sampleItems()} }

func (s *MemoryStore) List() []Item {
	items := make([]Item, len(s.items))
	for i, item := range s.items {
		items[i] = item
		items[i].Labels = append([]string(nil), item.Labels...)
	}
	return items
}

func (s *MemoryStore) Move(key string, status Status) error {
	for i := range s.items {
		if s.items[i].Key == key {
			s.items[i].Status = status
			return nil
		}
	}
	return errors.New("work item not found: " + key)
}

func Count(items []Item, status Status) int {
	n := 0
	for _, item := range items {
		if item.Status == status {
			n++
		}
	}
	return n
}

func sampleItems() []Item {
	return []Item{
		{Key: "SCRUM-5", Title: "Maintenance Mode", Labels: []string{"Redirection", "MVP"}, Status: ToDo},
		{Key: "SCRUM-7", Title: "Add email registration block list", Labels: []string{"Security", "MVP"}, Status: ToDo},
		{Key: "SCRUM-15", Title: "Webhook Notifications", Labels: []string{"Integration", "POST-MVP"}, Status: ToDo},
		{Key: "SCRUM-9", Title: "API Key Management", Labels: []string{"Integration", "POST-MVP"}, Status: ToDo},
		{Key: "SCRUM-13", Title: "One-Time Links", Labels: []string{"Data", "POST-MVP"}, Status: ToDo},
		{Key: "SCRUM-11", Title: "Import data from other platforms", Labels: []string{"Data", "POST-MVP"}, Status: ToDo},
		{Key: "SCRUM-8", Title: "Add MCP", Labels: []string{"Integration", "Data"}, Status: InProgress},
		{Key: "SCRUM-28", Title: "Integrate with Polar on the frontend", Labels: []string{"Payments", "MVP"}, Status: InProgress},
		{Key: "SCRUM-29", Title: "Internal Link Descriptions", Labels: []string{"Link-Management", "POST-MVP"}, Status: InProgress},
		{Key: "SCRUM-30", Title: "Links with expiration date", Labels: []string{"Data", "POST-MVP"}, Status: InProgress},
		{Key: "SCRUM-6", Title: "A-B Testing", Labels: []string{"Redirection", "POST-MVP"}, Status: InReview},
		{Key: "SCRUM-27", Title: "Fix referrers for password links", Labels: []string{"MVP"}, Status: InReview},
		{Key: "SCRUM-37", Title: "Bulk Actions", Labels: []string{"Link-Management", "POST-MVP"}, Status: Done},
		{Key: "SCRUM-31", Title: "Add more toasts on actions", Labels: []string{"UX", "MVP"}, Status: Done},
		{Key: "SCRUM-32", Title: "Add Redis", Labels: []string{"Data", "MVP"}, Status: Done},
		{Key: "SCRUM-33", Title: "Add search for links and tags", Labels: []string{"Data", "MVP"}, Status: Done},
		{Key: "SCRUM-34", Title: "Adjust behavior of archived links", Labels: []string{"UX", "MVP"}, Status: Done},
		{Key: "SCRUM-35", Title: "Animated icons on the sidebar", Labels: []string{"UX", "MVP"}, Status: Done},
	}
}
