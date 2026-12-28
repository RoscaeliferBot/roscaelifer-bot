package api

import (
	"context"
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/RoscaeliferBot/roscaelifer-bot/internal/shared/model"
)

type noteBody struct {
	ID        int64     `json:"id"`
	Title     string    `json:"title"`
	Content   string    `json:"content"`
	CreatedAt time.Time `json:"created_at"`
}

func toNoteBody(n model.Note) noteBody {
	return noteBody{ID: n.ID, Title: n.Title, Content: n.Content, CreatedAt: n.CreatedAt}
}

type createNoteInput struct {
	Body struct {
		Title   string `json:"title" minLength:"1" maxLength:"100"`
		Content string `json:"content,omitempty" maxLength:"2000"`
	}
}

type noteOutput struct {
	Body noteBody
}

type listNotesInput struct {
	Limit int `query:"limit" minimum:"1" maximum:"100" default:"20"`
}

type listNotesOutput struct {
	Body []noteBody
}

type deleteNoteInput struct {
	ID int64 `path:"id" minimum:"1"`
}

func (s *server) registerNotes(api huma.API) {
	huma.Register(api, huma.Operation{
		OperationID:   "create-note",
		Method:        http.MethodPost,
		Path:          "/notes",
		Summary:       "Create a note",
		Tags:          []string{"notes"},
		Security:      private,
		DefaultStatus: http.StatusCreated,
	}, func(ctx context.Context, in *createNoteInput) (*noteOutput, error) {
		note := model.Note{UserID: currentUser(ctx).ID, Title: in.Body.Title, Content: in.Body.Content}
		if err := s.db.WithContext(ctx).Create(&note).Error; err != nil {
			return nil, s.internalError(ctx, "failed to create note", err)
		}
		return &noteOutput{Body: toNoteBody(note)}, nil
	})

	huma.Register(api, huma.Operation{
		OperationID: "list-notes",
		Method:      http.MethodGet,
		Path:        "/notes",
		Summary:     "List your notes",
		Tags:        []string{"notes"},
		Security:    private,
	}, func(ctx context.Context, in *listNotesInput) (*listNotesOutput, error) {
		var notes []model.Note
		err := s.db.WithContext(ctx).Where("user_id = ?", currentUser(ctx).ID).
			Order("id DESC").Limit(in.Limit).Find(&notes).Error
		if err != nil {
			return nil, s.internalError(ctx, "failed to list notes", err)
		}
		out := &listNotesOutput{Body: make([]noteBody, 0, len(notes))}
		for _, note := range notes {
			out.Body = append(out.Body, toNoteBody(note))
		}
		return out, nil
	})

	huma.Register(api, huma.Operation{
		OperationID:   "delete-note",
		Method:        http.MethodDelete,
		Path:          "/notes/{id}",
		Summary:       "Delete one of your notes",
		Tags:          []string{"notes"},
		Security:      private,
		DefaultStatus: http.StatusNoContent,
		Errors:        []int{http.StatusNotFound},
	}, func(ctx context.Context, in *deleteNoteInput) (*struct{}, error) {
		// Filtering by owner prevents deleting other users' notes.
		res := s.db.WithContext(ctx).Where("id = ? AND user_id = ?", in.ID, currentUser(ctx).ID).Delete(&model.Note{})
		if res.Error != nil {
			return nil, s.internalError(ctx, "failed to delete note", res.Error)
		}
		if res.RowsAffected == 0 {
			return nil, huma.Error404NotFound("note not found")
		}
		return nil, nil
	})
}
