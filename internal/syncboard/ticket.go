package syncboard

import "fmt"

// Ticket is the full view of one work item from the upstream.
type Ticket struct {
	Key    string
	Title  string
	Body   string
	URL    string
	Status string
	Labels []string
}

// ViewTicket loads ticket details from the configured remote.
func (d *Dir) ViewTicket(key string) (Ticket, error) {
	cfg, err := d.LoadRemote()
	if err != nil {
		return Ticket{}, err
	}
	return viewTicket(cfg, key)
}

func viewTicket(cfg RemoteConfig, key string) (Ticket, error) {
	r, ok := remotes[cfg.Type]
	if !ok {
		return Ticket{}, fmt.Errorf("unknown remote type %q", cfg.Type)
	}
	return r.View(cfg, key)
}