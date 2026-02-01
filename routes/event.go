package routes

import (
	"event-api/models"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

func GetEvent(ctx *gin.Context) {
	eventid, err := strconv.ParseInt(ctx.Param("id"), 10, 64)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"ERROR": "invalid event id",
		})

		return
	}

	event, err := models.GetEvent(eventid)

	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"ERROR": "no event found",
		})


		return
	}

	ctx.JSON(200, event)

}
func GetEventsRoute(ctx *gin.Context) {
	events, err := models.GetAllEvents()
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"ERROR": "Something went wrong",
		})

		return
	}
	ctx.JSON(200, events)
}

func CreateEventRoute(ctx *gin.Context) {
	var events models.Event
	err := ctx.ShouldBindJSON(&events)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"message": "Bad request, please input  all fields ",
		})

		return
	}
	id := ctx.GetInt64("userId")
	events.UserId = id

	err = events.Save()
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"ERROR": "could not save event to database",
		})

		return
	}
	ctx.JSON(http.StatusCreated, gin.H{
		"message": "Event created",
		"event":   events,
	})
}

func updateEvent(ctx *gin.Context){
	eventId, err := strconv.ParseInt(ctx.Param("id"), 10, 64)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"ERROR": "invalid event id",
		})

		return
	}

	event, err := models.GetEvent(eventId)
	id := ctx.GetInt64("userId")

	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"ERROR": "no event found",
		})
		return
	}


	if id != event.Id {
		ctx.JSON(http.StatusUnauthorized, gin.H{
			"message": "Unauthorized request",
		})
		return
	}

	var updateEvent models.Event
	err = ctx.ShouldBindJSON(&updateEvent)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"message": "Bad request, please input  all fields ",
		})

		return
	}

	updateEvent.Id = event.Id
	err = updateEvent.UpdateEvent()

	if err != nil {
		ctx.JSON(404, gin.H{
			"error" : "failed to update event",
		})
	}
	ctx.JSON(200, gin.H{
		"message" : "success",
		"evevt" : updateEvent,
	})
}

func  deleteEvent (ctx *gin.Context) {
	eventId, err := strconv.ParseInt(ctx.Param("id"), 10, 64)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"ERROR": "invalid event id",
		})

		return
	}

	event, err := models.GetEvent(eventId)

	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"ERROR": "no event found",
		})
		return
	}

	err = event.DeleteEvent()

	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"ERROR": "error occured while trying to delete event",
		})
		return
	}

	ctx.JSON(200, gin.H{
		"message" : "event deleted successfully",
	})

}
