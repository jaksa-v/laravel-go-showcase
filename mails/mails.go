package mails

import (
	"fmt"

	"go.laravel.com/mail"
	"go.laravel.com/str"

	"app/models"
)

type Welcome struct {
	User models.User
}

func (m Welcome) Build() mail.Message {
	return mail.Message{
		Subject: "Welcome to Taskboard",
		View:    "mails.welcome",
		Data:    m,
	}
}

type ProjectReport struct {
	Project   models.Project
	Open      []models.Task
	Completed int
	Overdue   int
}

func (m ProjectReport) Build() mail.Message {
	return mail.Message{
		Subject: fmt.Sprintf("Status report: %s", m.Project.Name),
		View:    "mails.project-report",
		Data:    m,
	}
}

type ProjectFinished struct {
	Project models.Project
}

func (m ProjectFinished) Build() mail.Message {
	return mail.Message{
		Subject: fmt.Sprintf("Every task in %s is done 🎉", m.Project.Name),
		View:    "mails.project-finished",
		Data:    m,
	}
}

type OverdueReminder struct {
	User  models.User
	Tasks []models.Task
}

func (m OverdueReminder) Build() mail.Message {
	return mail.Message{
		Subject: fmt.Sprintf("You have %d overdue %s", len(m.Tasks), str.Plural("task", len(m.Tasks))),
		View:    "mails.overdue-reminder",
		Data:    m,
	}
}
