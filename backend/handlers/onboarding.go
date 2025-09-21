package handlers

import (
	"financial-quest/backend/models" // Import our models package
	"fmt"

	"github.com/gofiber/fiber/v2"
)

func HandleOnboarding(ctx *fiber.Ctx) error {
	data := new(models.OnboardingData)
	if err := ctx.BodyParser(data); err != nil {
		return err
	}
	fmt.Printf("Received onboarding data: %+v\n", data)
	return ctx.Status(fiber.StatusOK).JSON(fiber.Map{
		"quest_id":   "QUEST_1",
		"quest_name": "Escape the Poisoned Dungeon",
	})
}
