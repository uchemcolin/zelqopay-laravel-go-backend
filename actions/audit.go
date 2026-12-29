// Audit rows record actor, action, target, and before/after JSON for sensitive admin work.
package actions

import (
	"context"

	"uuid"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

// Audit writes one audit_logs row. Correlation id comes from the request, or a new UUID when none is set.
func Audit(ctx context.Context, actorType string, actorID *uuid.UUID, action, targetType string, targetID *uuid.UUID, before, after map[string]any, ip *string) error {
	correlation := web.RequestID(ctx)
	if correlation == "" {
		correlation = uuid.NewV7().String()
	}

	entry := models.AuditLog{
		ActorType:     actorType,
		ActorID:       actorID,
		Action:        action,
		TargetType:    targetType,
		TargetID:      targetID,
		Before:        db.JSON[map[string]any]{V: before},
		After:         db.JSON[map[string]any]{V: after},
		CorrelationID: correlation,
		IP:            ip,
	}

	return model.Create(ctx, &entry)
}
