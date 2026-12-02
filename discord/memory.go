package discord

import (
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/bwmarrin/discordgo"
)

func (b *Bot) memoryAction(options []*discordgo.ApplicationCommandInteractionDataOption) string {
	if len(options) == 0 {
		return b.agent.MemoryView()
	}

	action := options[0]

	switch action.Name {
	case "list":
		return b.agent.MemoryView()

	case "add":
		entry := action.GetOption("entry")
		if entry == nil {
			return "Memory text is required."
		}

		value := strings.TrimSpace(entry.StringValue())
		if value == "" {
			return "Memory cannot be empty."
		}
		if utf8.RuneCountInString(value) > 500 {
			return "Memory is too long. Maximum length is 500 characters."
		}

		if err := b.agent.SaveMemory(value); err != nil {
			return fmt.Sprintf("Could not save memory: %v", err)
		}
		return "Memory saved or already exists. Use `/memory list` to view it."

	case "update":
		indexOption := action.GetOption("index")
		entry := action.GetOption("entry")
		if indexOption == nil || entry == nil {
			return "Memory number and new text are required."
		}

		index := indexOption.IntValue()
		value := strings.TrimSpace(entry.StringValue())

		if index < 1 || index > 20 {
			return "Memory number must be between 1 and 20."
		}
		if value == "" {
			return "Memory cannot be empty."
		}
		if utf8.RuneCountInString(value) > 500 {
			return "Memory is too long. Maximum length is 500 characters."
		}

		if err := b.agent.UpdateMemory(int(index), value); err != nil {
			return fmt.Sprintf("Could not update memory: %v", err)
		}
		return fmt.Sprintf("Memory #%d updated.", index)

	case "delete":
		indexOption := action.GetOption("index")
		if indexOption == nil {
			return "Memory number is required."
		}

		index := indexOption.IntValue()
		if index < 1 || index > 20 {
			return "Memory number must be between 1 and 20."
		}

		if err := b.agent.DeleteMemory(int(index)); err != nil {
			return fmt.Sprintf("Could not delete memory: %v", err)
		}
		return fmt.Sprintf("Memory #%d deleted.", index)

	default:
		return "Use `/memory list`, `/memory add`, `/memory update`, or `/memory delete`."
	}
}
