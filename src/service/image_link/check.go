// Package imagelink holds the rule every saved image follows: it is a link that
// opens as an image.
package imagelink

import (
	"context"

	"github.com/zakiverse/zakiverse-api/core/code"
	"github.com/zakiverse/zakiverse-api/src/outbound/image"
	"github.com/zakiverse/zakiverse-api/util/validator"
)

// Check opens link. A nil link, or one equal to the saved value, passes, so an
// item whose image has since gone can still be edited.
func Check(ctx context.Context, client *image.Client, field string, link, saved *string) code.I {
	if link == nil || (saved != nil && *link == *saved) {
		return code.OK()
	}
	if err := client.Check(ctx, *link); err != nil {
		return code.ImageLinkInvalid.Err().WithError(err).WithFields(validator.FieldError{
			Field:         field,
			RejectedValue: *link,
			Rule:          "image_link",
		})
	}
	return code.OK()
}
