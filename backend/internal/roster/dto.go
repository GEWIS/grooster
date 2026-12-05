package roster

import (
	"GEWIS-Rooster/internal/models"
	"time"
)

type CreateRequest struct {
	Name string `json:"name"`

	Date time.Time `json:"date"`

	Shifts []string `json:"shifts"`

	TemplateID *uint `json:"templateId"`
} // @name RosterCreateRequest

type UpdateRequest struct {
	Name *string `json:"name"`

	Date *time.Time `json:"date"`

	Saved *bool `json:"saved"`
} // @name RosterUpdateRequest

type ShiftCreateRequest struct {
	Name string `json:"name"`
} // @name ShiftCreateRequest

type ShiftUpdateRequest struct {
	Order *int `json:"order"`

	// Omit to leave the shift group unchanged, or send null to remove the shift from its group.
	ShiftGroupID NullableUint `json:"shiftGroupId" swaggertype:"integer" extensions:"x-nullable"`
} // @name ShiftUpdateRequest

type AnswerCreateRequest struct {
	UserID uint `json:"userId"`

	RosterShiftID uint `json:"rosterShiftId"`

	Value string `json:"value"`
} // @name AnswerCreateRequest

type AnswerUpdateRequest struct {
	Value string `json:"value"`
} // @name AnswerUpdateRequest

type CommentCreateRequest struct {
	UserID uint `json:"userId"`

	Comment string `json:"comment" binding:"required,max=250"`
} // @name CommentCreateRequest

type SavedShiftUpdateRequest struct {
	UserIDs []uint `json:"users"`
} // @name SavedShiftUpdateRequest

type SavedShiftResponse struct {
	SavedShifts []*models.SavedShift `json:"savedShifts"`

	SavedShiftOrdering []*models.SavedShiftOrdering `json:"savedShiftOrdering"`
} // @name SavedShiftResponse

type FilterParams struct {
	ID       *uint      `form:"id"`
	Date     *time.Time `form:"date" time_format:"2006-01-02"`
	Archived *bool      `form:"archived"`
} // @name RosterFilterParams

type TemplateCreateRequest struct {
	Name string `json:"name"`

	Shifts []string `json:"shifts"`
} // @name TemplateCreateRequest

// TODO updating roster templates does not yet work

type TemplateUpdateParams struct {
	Name string `json:"name"`

	Shifts []string `json:"shifts"`
} // @name TemplateUpdateParams

type TemplateShiftUpdateRequest struct {
	ShiftGroupID *uint `json:"shiftGroupId"`
} // @name TemplateShiftUpdateRequest

type TemplateShiftPreferenceCreateRequest struct {
	UserID uint `json:"userId"`

	RosterTemplateShiftID uint `json:"rosterTemplateShiftID"`

	Preference string `json:"preference"`
} // @name TemplateShiftPreferenceCreateRequest

type TemplateShiftPreferenceFilterParams struct {
	UserID uint `form:"userId"`
} // @name TemplateShiftPreferenceFilterParams

type TemplateShiftPreferenceUpdateRequest struct {
	Preference string `json:"preference"`
} // @name TemplateShiftPreferenceUpdateRequest

type ShiftGroupCreateRequest struct {
	Name string `json:"name" binding:"required"`
} // @name ShiftGroupCreateRequest

type GroupPriorityUpdateParam struct {
	UserID uint `json:"userId" binding:"required"`

	Priority models.GroupPriority `json:"priority" binding:"required"`
} // @name GroupPriorityUpdateParam

type PushToBottomRequest struct {
	UserID uint `json:"userId" binding:"required"`
} // @name PushToBottomRequest

type RosterResponsibleCreateRequest struct {
	UserID uint `json:"userId" binding:"required"`
} // @name RosterResponsibleCreateRequest
