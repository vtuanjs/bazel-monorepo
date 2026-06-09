package usecase

import roledomain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/role/domain"

func createTestInput() roledomain.CreateInput {
	return roledomain.CreateInput{Name: "Admin", Group: "INTERNAL", Description: "Admin role"}
}
