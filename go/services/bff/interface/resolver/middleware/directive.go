package middleware

import (
	"context"
	"fmt"

	"github.com/99designs/gqlgen/graphql"

	"github.com/kajirita2002/sns/go/services/bff/domain/model"
)

// DirectiveConfig holds configuration for GraphQL directives
type DirectiveConfig struct {
	Auth    AuthDirective
	HasRole HasRoleDirective
}

// AuthDirective handles @auth directive
type AuthDirective func(ctx context.Context, obj interface{}, next graphql.Resolver) (interface{}, error)

// NewAuthDirective creates a new auth directive handler
func NewAuthDirective() AuthDirective {
	return func(ctx context.Context, obj interface{}, next graphql.Resolver) (interface{}, error) {
		// Check if user is authenticated
		userID := GetUserID(ctx)
		if userID == "" {
			return nil, fmt.Errorf("authentication required")
		}

		// Continue to the next resolver
		return next(ctx)
	}
}

// HasRoleDirective handles @hasRole directive
type HasRoleDirective func(ctx context.Context, obj interface{}, next graphql.Resolver, role string) (interface{}, error)

// NewHasRoleDirective creates a new hasRole directive handler
func NewHasRoleDirective() HasRoleDirective {
	return func(ctx context.Context, obj interface{}, next graphql.Resolver, requiredRole string) (interface{}, error) {
		// Check if user is authenticated
		userID := GetUserID(ctx)
		if userID == "" {
			return nil, fmt.Errorf("authentication required")
		}

		// Get user role from context (should be loaded during auth)
		userRole := getUserRole(ctx)
		if userRole == "" {
			return nil, fmt.Errorf("user role not found")
		}

		// Check if user has required role
		if !hasRequiredRole(userRole, requiredRole) {
			return nil, fmt.Errorf("insufficient permissions: requires %s role", requiredRole)
		}

		// Continue to the next resolver
		return next(ctx)
	}
}

// getUserRole retrieves user role from context
func getUserRole(ctx context.Context) string {
	// This would typically be set during authentication
	// For now, we'll use a placeholder
	if v := ctx.Value("userRole"); v != nil {
		return v.(string)
	}
	return ""
}

// hasRequiredRole checks if user has the required role
func hasRequiredRole(userRole, requiredRole string) bool {
	// Define role hierarchy
	roleHierarchy := map[string]int{
		"USER":      1,
		"MODERATOR": 2,
		"ADMIN":     3,
	}

	userLevel, userOk := roleHierarchy[userRole]
	requiredLevel, reqOk := roleHierarchy[requiredRole]

	if !userOk || !reqOk {
		return false
	}

	// User can access if their role level is equal or higher
	return userLevel >= requiredLevel
}

// ComplexityConfig configures query complexity limits
type ComplexityConfig struct {
	MaxComplexity int
	Calculators   map[string]ComplexityCalculator
}

// ComplexityCalculator calculates complexity for a field
type ComplexityCalculator func(childComplexity int, args map[string]interface{}) int

// DefaultComplexityCalculators returns default complexity calculators
func DefaultComplexityCalculators() map[string]ComplexityCalculator {
	return map[string]ComplexityCalculator{
		// User queries
		"Query.users": func(childComplexity int, args map[string]interface{}) int {
			first, ok := args["first"].(int)
			if !ok || first <= 0 {
				first = 20 // default
			}
			return first * childComplexity
		},

		// Post queries
		"Query.posts": func(childComplexity int, args map[string]interface{}) int {
			first, ok := args["first"].(int)
			if !ok || first <= 0 {
				first = 20 // default
			}
			return first * childComplexity
		},

		// User.posts
		"User.posts": func(childComplexity int, args map[string]interface{}) int {
			first, ok := args["first"].(int)
			if !ok || first <= 0 {
				first = 20 // default
			}
			return first * childComplexity
		},

		// Post.comments
		"Post.comments": func(childComplexity int, args map[string]interface{}) int {
			first, ok := args["first"].(int)
			if !ok || first <= 0 {
				first = 20 // default
			}
			return first * childComplexity
		},

		// Search
		"Query.search": func(childComplexity int, args map[string]interface{}) int {
			first, ok := args["first"].(int)
			if !ok || first <= 0 {
				first = 20 // default
			}
			// Search is more expensive
			return first * childComplexity * 2
		},
	}
}

// FieldMiddleware provides field-level middleware
type FieldMiddleware struct {
	// Field resolvers that need special handling
}

// NewFieldMiddleware creates a new field middleware
func NewFieldMiddleware() *FieldMiddleware {
	return &FieldMiddleware{}
}

// CanEdit checks if the current user can edit an object
func (m *FieldMiddleware) CanEdit(ctx context.Context, obj interface{}) (bool, error) {
	userID := GetUserID(ctx)
	if userID == "" {
		return false, nil
	}

	// Check based on object type
	switch v := obj.(type) {
	case *model.Post:
		return v.AuthorID == userID, nil
	case *model.Comment:
		return v.AuthorID == userID, nil
	case *model.User:
		return v.ID == userID, nil
	default:
		return false, nil
	}
}

// CanDelete checks if the current user can delete an object
func (m *FieldMiddleware) CanDelete(ctx context.Context, obj interface{}) (bool, error) {
	userID := GetUserID(ctx)
	if userID == "" {
		return false, nil
	}

	userRole := getUserRole(ctx)

	// Admins can delete anything
	if userRole == "ADMIN" {
		return true, nil
	}

	// Check based on object type
	switch v := obj.(type) {
	case *model.Post:
		return v.AuthorID == userID, nil
	case *model.Comment:
		return v.AuthorID == userID, nil
	case *model.User:
		// Users can only delete their own account
		return v.ID == userID, nil
	default:
		return false, nil
	}
}

// IsLiked checks if the current user has liked an object
func (m *FieldMiddleware) IsLiked(ctx context.Context, obj interface{}) (bool, error) {
	userID := GetUserID(ctx)
	if userID == "" {
		return false, nil
	}

	// This would typically check against a likes table
	// For now, return false
	return false, nil
}

// IsFollowing checks if the current user is following another user
func (m *FieldMiddleware) IsFollowing(ctx context.Context, targetUserID string) (bool, error) {
	userID := GetUserID(ctx)
	if userID == "" {
		return false, nil
	}

	// This would typically check against a follows table
	// For now, return false
	return false, nil
}

// IsFollowedBy checks if another user is following the current user
func (m *FieldMiddleware) IsFollowedBy(ctx context.Context, sourceUserID string) (bool, error) {
	userID := GetUserID(ctx)
	if userID == "" {
		return false, nil
	}

	// This would typically check against a follows table
	// For now, return false
	return false, nil
}
