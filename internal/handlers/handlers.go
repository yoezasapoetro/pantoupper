package handlers

import (
	"github.com/gofiber/fiber/v2"
)

type MetricsHandler interface {
	GetMetricsHandler() func(c *fiber.Ctx) error
}

type MetricsHandlerImpl struct{}

func (h *MetricsHandlerImpl) GetMetricsHandler() func(c *fiber.Ctx) error {
	return func(c *fiber.Ctx) error {
		return c.SendString("GetMetricsHandler")
	}
}

func NewMetricsHandler() MetricsHandler {
	return &MetricsHandlerImpl{}
}

func RegisterRouteHandlers(app *fiber.App) {
	app.Get("/metrics", func(c *fiber.Ctx) error {
		// implement two method live (every 5 seconds fetch new metrics) and static meaning every hour should be fetch new metrics
		// leverage database to store every details so we dont rely much on the windows DB. hence we aim to get our own analytics then
		// display all metrics from cpu, memory, and disk (network coming soon)
		// this can only be viewed when user successful paired with server, otherwise produce 404
		// implement cache every 1 min to prevent each seconds request data from server

		return nil
	})

	app.Post("/pair", func(c *fiber.Ctx) error {
		// TODO: pair verification should be once, whenever otp request expired produce new one, and every server started the otp code should be different
		// meaning we dont provide similar code again.
		// leverage database to store successful token and refresh token every time user requesting
		// no expired access token, so we need to make sure user got fresh token every time the token produce expiration
		// the paired act as login on the website so the user only need to verify it through mobile app
		return nil
	})

	app.Get("/pair", func(c *fiber.Ctx) error {
		// TODO: pair request
		// implement simple otp request for first release only capable to produce otp code through command line instead of desktop app (coming soon)
		return nil
	})

	app.Get("/info", func(c *fiber.Ctx) error {
		// TODO: display basic computer system info and operating system
		// this can only be viewed when user successful paired with server, otherwise produce 404
		return nil
	})
}
