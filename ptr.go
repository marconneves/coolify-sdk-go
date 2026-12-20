package coolify_sdk

// Ptr returns a pointer to v. Optional fields of the DTOs are pointers, so
// that an unset field is left out of the request:
//
//	sdk.Application.Update(ctx, uuid, &application.UpdateApplicationDTO{Name: coolify_sdk.Ptr("api")})
func Ptr[T any](v T) *T { return &v }
