package queue

type Queue struct {
	Name         string
	PendingTasks int
}

func New(name string) *Queue {
	return &Queue{
		Name: name,
	}
}
