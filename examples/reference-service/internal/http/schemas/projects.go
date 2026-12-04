package schemas

import (
	"time"

	"example.com/projectsvc/internal/domain"
)

// Project is the response body for a project.
type Project struct {
	ID         ProjectID     `json:"id" validate:"required" spec:"project-id" example:"prj_01J9Z3"`
	Name       string        `json:"name" validate:"required" example:"Payments"`
	Budget     *domain.Money `json:"budget" spec:"money" description:"What the project may spend, if it has a limit."`
	RelatedIDs []ProjectID   `json:"related_ids" spec:"project-id" description:"Projects this one depends on." example:"[\"prj_01J9Z3\"]"`
	CreatedAt  time.Time     `json:"created_at" validate:"required"`
}
