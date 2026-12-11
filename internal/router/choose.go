package router

import (
	"fmt"
	"net/http"
	"slices"
	"strings"

	"github.com/Justin-Arnold/go-api-dungeon/internal/dungeon"
	"github.com/Justin-Arnold/go-api-dungeon/internal/session"
)

func HandleChoose(w http.ResponseWriter, r *http.Request) {

	pathParts := strings.Split(r.URL.Path, "/")
	if len(pathParts) != 3 {
		http.NotFound(w, r)
		return
	}

	choice := pathParts[2]
	if choice == "" {
		http.Error(w, "You must choose something!", http.StatusBadRequest)
		return
	}

	gameState, error := session.GetGameState(r)
	if error != nil {
		http.Error(w, "Error retrieving game state", http.StatusInternalServerError)
		return
	}

	//get current room type
	roomType := gameState.CurrentRoomType

	switch roomType {
	case dungeon.RoomTypeEvent:
		handleEventRoomChoice(w, r, choice, gameState)
		returnToRoomWithReward(w, r, gameState.CurrentRoom)
	default:
		fmt.Println("Unknown room type")
	}

}

func handleEventRoomChoice(w http.ResponseWriter, r *http.Request, choice string, state session.GameState) {
	choices := make([]string, len(state.EventChoices))
	for i, choice := range state.EventChoices {
		choices[i] = choice.Text
	}
	if !slices.Contains(choices, choice) {
		fmt.Println("Invalid choice", choices)
		return
	}

	reward := getChoiceReward(choice, state.EventChoices)
	state.Reward = reward

	session.SetGameState(w, r, state)
}

func getChoiceReward(choiceText string, eventChoices []dungeon.Option) dungeon.Reward {
	for _, option := range eventChoices {
		lowercaseText := strings.ToLower(option.Text)
		lowercaseChoice := strings.ToLower(choiceText)
		if lowercaseText == lowercaseChoice {
			return option.Reward
		}
	}
	return dungeon.Reward{}
}

func returnToRoomWithReward(w http.ResponseWriter, r *http.Request, newRoomID string) {
	redirectCookie := &http.Cookie{
		Name:     "redirect-token",
		Value:    "true",
		Path:     "/",
		MaxAge:   10, // Short-lived
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteStrictMode,
	}
	http.SetCookie(w, redirectCookie)

	http.Redirect(w, r, fmt.Sprintf("/room/%s", newRoomID), http.StatusSeeOther)
}
