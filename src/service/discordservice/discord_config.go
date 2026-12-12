package discordservice

import (
	"encoding/json"
	"errors"
	"log"
	"os"
	"strings"

	"github.com/bwmarrin/discordgo"
)

// ServiceID is used as an identifier for sending/receiving using discord.
const ServiceID = "Discord"

// DiscordConfig has data required for discord to work (e.g. Token).
type DiscordConfig struct {
	Token                      string
	ChannelIDsToReportErrorsTo []string
}

// getConfig reads a local json file and/or environment variables (DISCORD_TOKEN,
// DISCORD_ERROR_CHANNEL_IDS) to return a configuration object to load discord.
// Environment variables take precedence over values in the JSON file so secrets
// do not need to be stored on disk.
func getConfig(filepath string) (*DiscordConfig, error) {
	const tokenDefault = "TOKEN"

	envToken := strings.TrimSpace(os.Getenv("DISCORD_TOKEN"))
	envChannelsRaw := strings.TrimSpace(os.Getenv("DISCORD_ERROR_CHANNEL_IDS"))

	var config DiscordConfig
	_, statErr := os.Stat(filepath)
	if os.IsNotExist(statErr) {
		if envToken == "" {
			example := &DiscordConfig{Token: tokenDefault}
			bytes, err := json.Marshal(example)
			if err != nil {
				log.Printf("Unable to create an example json (haven't even tried creating a file yet).")
				return nil, err
			}

			file, err := os.Create(filepath)
			if err != nil {
				log.Printf("Unable to create file: %s", filepath)
				return nil, err
			}
			defer func() { _ = file.Close() }()

			_, err = file.Write(bytes)
			if err != nil {
				log.Printf("Unable to write to file: %s", filepath)
				return nil, err
			}
			log.Printf("Wrote an example to %s", filepath)
			return nil, errors.New("did not exist")
		}
	} else if statErr != nil {
		return nil, statErr
	} else {
		bytes, err := os.ReadFile(filepath)
		if err != nil {
			log.Printf("Unable to read file: %s", filepath)
			return nil, err
		}

		if err = json.Unmarshal(bytes, &config); err != nil {
			log.Printf("Unable to unmarshal file: %s", filepath)
			return nil, err
		}
	}

	if envToken != "" {
		config.Token = envToken
	}

	if envChannelsRaw != "" {
		parts := strings.Split(envChannelsRaw, ",")
		channels := make([]string, 0, len(parts))
		for _, p := range parts {
			if trimmed := strings.TrimSpace(p); trimmed != "" {
				channels = append(channels, trimmed)
			}
		}
		config.ChannelIDsToReportErrorsTo = channels
	}

	if config.Token == "" || config.Token == tokenDefault {
		log.Printf("Discord token is missing or default. Set DISCORD_TOKEN or update: %s", filepath)
		return nil, errors.New("default or missing token")
	}

	return &config, nil
}

// NewDiscords Creates subject and sender service adapters for discord.
// Discord is loaded using information from a file
func NewDiscords(filepath string) (*DiscordSubject, *DiscordSender, *discordgo.Session, error) {
	config, err := getConfig(filepath) // Get token
	if err != nil {
		return nil, nil, nil, err
	}

	discord, err := discordgo.New("Bot " + config.Token)
	if err != nil {
		return nil, nil, nil, err
	}

	err = discord.Open()
	if err != nil {
		return nil, nil, nil, err
	}

	discordSubject := DiscordSubject{
		discord:                    discord,
		channelIDsToReportErrorsTo: config.ChannelIDsToReportErrorsTo,
	}

	// Register the messageCreate func as a callback for MessageCreate events.
	discord.AddHandler(discordSubject.messageCreate)
	discord.AddHandler(discordSubject.messageUpdate)

	err = discord.UpdateGameStatus(0, "!help")
	if err != nil {
		return nil, nil, nil, err
	}

	return &discordSubject, &DiscordSender{discord: discord}, discord, nil
}
