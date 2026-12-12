package discordservice

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"image/png"
	"log"
	"strconv"
	"strings"

	"github.com/BKrajancic/boby/m/v2/src/command"
	"github.com/BKrajancic/boby/m/v2/src/service"
	"github.com/BKrajancic/boby/m/v2/src/storage"
	"github.com/bwmarrin/discordgo"
)

// A DiscordSubject receives messages from discord, and passes events to its observers.
type DiscordSubject struct {
	discord                    *discordgo.Session
	observers                  []command.Command
	storage                    *storage.Storage
	channelIDsToReportErrorsTo []string
}

// SetStorage sets an object to use for storage/retrieval purposes.
func (d *DiscordSubject) SetStorage(storage *storage.Storage) {
	d.storage = storage
}

// syncGlobalCommands registers the bot's current commands globally via bulk overwrite.
func (d *DiscordSubject) syncGlobalCommands() error {
	appID := d.discord.State.User.ID
	appCmds := make([]*discordgo.ApplicationCommand, 0, len(d.observers))
	for _, cmd := range d.observers {
		c := commandToApplicationCommand(cmd)
		appCmds = append(appCmds, &c)
	}
	if _, err := d.discord.ApplicationCommandBulkOverwrite(appID, "", appCmds); err != nil {
		log.Printf("Error syncing global slash commands: %v", err)
		return err
	}
	return nil
}

// Load registers Discord event handlers, opens the gateway session, and syncs slash commands.
// SetStorage and Register must be called before Load so handlers never observe nil storage or incomplete commands.
func (d *DiscordSubject) Load() error {
	if d.storage == nil || *d.storage == nil {
		return errors.New("storage must be set before calling Load")
	}

	d.Register(
		command.Command{
			Trigger: "help",
			Help:    "Provides information on how to use the bot.",
			Exec:    d.helpExec,
		},
	)

	d.discord.AddHandler(d.messageCreate)
	d.discord.AddHandler(d.messageUpdate)
	d.discord.AddHandler(d.onSlashCommand)

	if err := d.discord.Open(); err != nil {
		return err
	}

	if err := d.discord.UpdateGameStatus(0, "Bot is reloading..."); err != nil {
		log.Println("Unable to set the game status", err)
	}

	return d.syncGlobalCommands()
}

// UnloadUselessCommands removes any legacy per-guild slash commands so global commands are not duplicated.
func (d *DiscordSubject) UnloadUselessCommands() {
	appID := d.discord.State.User.ID
	for _, guild := range d.discord.State.Guilds {
		if _, err := d.discord.ApplicationCommandBulkOverwrite(appID, guild.ID, []*discordgo.ApplicationCommand{}); err != nil {
			log.Printf("Error clearing legacy guild slash commands for guild '%s': %v", guild.ID, err)
		}
	}
}

func commandToApplicationCommand(cmd command.Command) discordgo.ApplicationCommand {
	help := cmd.Help
	limit := 100
	if len(help) > limit {
		help = help[0:limit]
	}

	types := map[string]discordgo.ApplicationCommandOptionType{
		"string": discordgo.ApplicationCommandOptionString,
		"int":    discordgo.ApplicationCommandOptionInteger,
		"bool":   discordgo.ApplicationCommandOptionBoolean,
		"user":   discordgo.ApplicationCommandOptionUser,
		"role":   discordgo.ApplicationCommandOptionRole,
	}

	options := []*discordgo.ApplicationCommandOption{}
	for _, parameter := range cmd.Parameters {
		option := discordgo.ApplicationCommandOption{
			Type:        types[parameter.Type],
			Name:        parameter.Name,
			Description: parameter.Description,
			Required:    true,
		}
		options = append(options, &option)
	}
	command := discordgo.ApplicationCommand{
		Name:        cmd.Trigger,
		Description: help,
		Options:     options,
	}
	return command
}

// Register will add an observer that will handle discord messages being received.
func (d *DiscordSubject) Register(cmd command.Command) {
	d.observers = append(d.observers, cmd)
}

// ID returns the discord service ID, this is the same for all DiscordSubject objects.
func (*DiscordSubject) ID() string {
	return ServiceID
}

// Close will safely close all objects that are managed by this object.
func (d *DiscordSubject) Close() {
	if err := d.discord.Close(); err != nil {
		log.Printf("error closing discord session: %v", err)
	}
}

func (d *DiscordSubject) messageUpdate(s *discordgo.Session, m *discordgo.MessageUpdate) {
	d.onMessage(s, m.Message)
}

func (d *DiscordSubject) messageCreate(s *discordgo.Session, m *discordgo.MessageCreate) {
	d.onMessage(s, m.Message)
}

func interactionUser(i *discordgo.InteractionCreate) *discordgo.User {
	if i == nil {
		return nil
	}
	if i.User != nil {
		return i.User
	}
	if i.Member != nil {
		return i.Member.User
	}
	return nil
}

func interactionUsername(i *discordgo.InteractionCreate) string {
	if u := interactionUser(i); u != nil {
		return u.Username
	}
	return "unknown"
}

func formatOptionValue(opt *discordgo.ApplicationCommandInteractionDataOption) string {
	if opt == nil {
		return ""
	}
	return fmt.Sprint(opt.Value)
}

func (d *DiscordSubject) onSlashCommand(s *discordgo.Session, i *discordgo.InteractionCreate) {
	if i == nil || i.Type != discordgo.InteractionApplicationCommand {
		return
	}

	memberRoles := []string{}
	if i.Member != nil {
		memberRoles = i.Member.Roles
	}
	discordUser := interactionUser(i)
	if discordUser == nil {
		return
	}

	conversation := service.Conversation{
		ServiceID:      d.ID(),
		ConversationID: i.ChannelID,
		GuildID:        i.GuildID,
		Admin:          d.isAdmin(s, discordUser.ID, i.GuildID, memberRoles),
	}

	user := service.User{
		Name:      discordUser.ID,
		ServiceID: d.ID(),
	}
	nick := discordUser.Username
	if i.Member != nil && i.Member.Nick != "" {
		nick = i.Member.Nick
	}

	cmdData := i.ApplicationCommandData()
	target := cmdData.Name
	footerText := "Requested by " + nick + ": /" + target
	input := []interface{}{}
	for _, val := range cmdData.Options {
		input = append(input, val.Value)
		footerText += " " + formatOptionValue(val)
	}

	embeds := &([]*discordgo.MessageEmbed{})

	sink := func(conversation service.Conversation, msg service.Message) error {
		embed := MsgToEmbed(msg)
		embed.Footer = &discordgo.MessageEmbedFooter{Text: footerText}
		currEmbeds := append(*embeds, &embed)
		embeds = &currEmbeds
		whitespace := " "
		response := discordgo.WebhookEdit{
			Content: &whitespace,
			Embeds:  embeds,
		}

		_, err := s.InteractionResponseEdit(i.Interaction, &response)
		if err != nil {
			d.handleInteractionError(i, "error when editing", err)
			return nil
		}

		if msg.Image != nil {
			err := d.SendImage(msg.Image, i.ChannelID, s, &discordgo.MessageEmbed{})

			if err != nil {
				d.handleInteractionError(i, "error when sending image", err)
			}

			return nil
		}

		return nil
	}

	for j := range d.observers {
		if d.observers[j].Trigger == target {
			err := s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
				Type: discordgo.InteractionResponseDeferredChannelMessageWithSource,
			})
			if err != nil {
				d.handleInteractionError(i, "responding to interaction", err)
			}

			err = d.observers[j].Exec(conversation, user, input, d.storage, sink)
			if err != nil {
				d.handleInteractionError(i, "executing command", err)
			}

			if len(*embeds) == 0 {
				err = s.InteractionResponseDelete(i.Interaction)
				if err != nil {
					d.handleInteractionError(i, "deleting interaction", err)
				}
			}
			break
		}
	}
}

// SendImage sends an embed with an image to channelID.“
func (d *DiscordSubject) SendImage(image image.Image, channelID string, s *discordgo.Session, embed *discordgo.MessageEmbed) error {
	var buffer bytes.Buffer
	err := png.Encode(&buffer, image)
	if err != nil {
		return fmt.Errorf("error when encoding png: %s", err)
	}

	filename := "filename.png"
	embed.Image = &discordgo.MessageEmbedImage{
		URL: "attachment://" + filename,
	}

	_, err = s.ChannelMessageSendComplex(
		channelID,
		&discordgo.MessageSend{
			Embed: embed,
			Files: []*discordgo.File{
				{
					Name:        filename,
					Reader:      &buffer,
					ContentType: "image/png",
				},
			},
		},
	)

	if err != nil {
		return fmt.Errorf("error when sending message with image: %s", err)
	}

	return nil
}

func (d *DiscordSubject) onMessage(s *discordgo.Session, m *discordgo.Message) {
	if m == nil || m.Author == nil || d.storage == nil || *d.storage == nil || (s != nil && s.State != nil && s.State.User != nil && m.Author.ID == s.State.User.ID) {
		return
	}

	inputSplit := strings.Split(m.Content, " ")
	target := inputSplit[0]

	guild := service.Guild{
		ServiceID: d.ID(),
		GuildID:   m.GuildID,
	}
	prefix, ok := (*d.storage).GetGuildValue(guild, "prefix")
	if !ok {
		d.handleMessageError(m, "guild prefix was not found, nor was a default, exiting", nil)
		return
	}

	matchedIndices := make([]int, 0, 1)
	for j := range d.observers {
		trigger := fmt.Sprintf("%s%s", prefix, d.observers[j].Trigger)
		if trigger == target {
			matchedIndices = append(matchedIndices, j)
		}
	}
	if len(matchedIndices) == 0 {
		return
	}

	if m.MessageReference != nil && m.MessageReference.ChannelID != "" && m.MessageReference.MessageID != "" {
		msg, err := s.ChannelMessage(m.MessageReference.ChannelID, m.MessageReference.MessageID)
		if err == nil && msg.Content != "" {
			m.Content = strings.Join([]string{m.Content, msg.Content}, " ")
			inputSplit = strings.Split(m.Content, " ")
		}
	}

	memberRoles := []string{}
	if m.Member != nil {
		memberRoles = m.Member.Roles
	}

	conversation := service.Conversation{
		ServiceID:      d.ID(),
		ConversationID: m.ChannelID,
		GuildID:        m.GuildID,
		Admin:          d.isAdmin(s, m.Author.ID, m.GuildID, memberRoles),
	}

	user := service.User{
		Name:      m.Author.ID,
		ServiceID: d.ID(),
	}

	sink := func(destination service.Conversation, msg service.Message) error {
		embed := MsgToEmbed(msg)
		embed.Footer = &discordgo.MessageEmbedFooter{
			Text: "Requested by " + m.Author.Username + ": " + m.Content,
		}

		if msg.Image != nil {
			err := d.SendImage(msg.Image, destination.ConversationID, s, &embed)
			if err != nil {
				d.handleMessageError(m, "error when sending image", err)
			}
			return nil
		}

		_, err := d.discord.ChannelMessageSendEmbed(destination.ConversationID, &embed)
		if err != nil {
			d.handleMessageError(m, "error when sending message response", err)
		}

		return nil
	}

	for _, j := range matchedIndices {
		parsers := parserDiscord()
		parameters := []string{}
		for _, parameter := range d.observers[j].Parameters {
			parameters = append(parameters, parameter.Type)
		}

		input, err := service.ParseInput(parsers, inputSplit[1:], parameters)
		if err != nil {
			d.handleMessageError(m, "error when parsing input", err)
			continue
		}

		err = d.observers[j].Exec(conversation, user, input, d.storage, sink)
		if err != nil {
			d.handleMessageError(m, "error when executing command", err)
		}
	}
}

func parserDiscord() service.Parser {
	parser := service.ParserBasic()
	snipID := func(input string) (interface{}, error) {
		if len(input) < 5 || !strings.HasPrefix(input, "<@") || !strings.HasSuffix(input, ">") {
			return nil, fmt.Errorf("invalid mention: %q", input)
		}
		trimmed := strings.TrimSuffix(strings.TrimPrefix(input, "<@"), ">")
		trimmed = strings.TrimPrefix(trimmed, "!")
		trimmed = strings.TrimPrefix(trimmed, "&")
		if trimmed == "" {
			return nil, fmt.Errorf("invalid mention: %q", input)
		}
		return trimmed, nil
	}
	parser["user"] = snipID
	parser["role"] = snipID
	return parser
}

func (d *DiscordSubject) isAdmin(s *discordgo.Session, authorID string, guildID string, roles []string) bool {
	if guildID == "" {
		return true
	}

	var discordGuild *discordgo.Guild
	if s != nil && s.State != nil {
		if g, err := s.State.Guild(guildID); err == nil {
			discordGuild = g
		}
	}
	if discordGuild == nil && s != nil {
		if g, err := s.Guild(guildID); err == nil {
			discordGuild = g
		}
	}
	if discordGuild != nil && discordGuild.OwnerID == authorID {
		return true
	}

	guild := service.Guild{
		ServiceID: d.ID(),
		GuildID:   guildID,
	}
	hasStorage := d.storage != nil && *d.storage != nil
	if hasStorage && ((*d.storage).IsAdmin(guild, authorID) ||
		(*d.storage).IsAdmin(guild, fmt.Sprintf("<@!%s>", authorID)) ||
		(*d.storage).IsAdmin(guild, fmt.Sprintf("<@%s>", authorID))) {
		return true
	}

	for _, role := range roles {
		if discordGuild != nil {
			for _, guildRole := range discordGuild.Roles {
				if role != guildRole.ID {
					continue
				}

				adminPermissions := []int64{
					discordgo.PermissionAdministrator,
					discordgo.PermissionManageGuild,
					discordgo.PermissionManageWebhooks,
				}

				for _, permission := range adminPermissions {
					if (guildRole.Permissions & permission) == permission {
						return true
					}
				}
			}
		}

		if hasStorage && ((*d.storage).IsAdmin(guild, role) || (*d.storage).IsAdmin(guild, fmt.Sprintf("<@&%s>", role))) {
			return true
		}
	}
	return false
}

func (d *DiscordSubject) helpExec(conversation service.Conversation, user service.User, _ []interface{}, storage *storage.Storage, sink func(service.Conversation, service.Message) error) error {
	fields := make([]service.MessageField, 0)
	prefix, ok := (*storage).GetGuildValue(conversation.Guild(), "prefix")

	if !ok {
		prefix = ""
	}

	for i, command := range d.observers {
		fields = append(fields, service.MessageField{
			Field: fmt.Sprintf(
				"%s. %s%s %s",
				strconv.Itoa(i+1),
				prefix,
				command.Trigger,
				command.HelpInput,
			),
			Value: command.Help,
		})
	}

	fields = append(fields, service.MessageField{
		Field: "Contribute to this project at: ",
		Value: command.Repo,
	})

	const batchSize = 25
	for i := 0; i < len(fields); i += batchSize {
		batch := fields[i:min(i+batchSize, len(fields))]
		err := sink(
			conversation,
			service.Message{
				Title:  "Help",
				Fields: batch,
			},
		)

		if err != nil {
			return err
		}
	}

	return nil
}

func (d *DiscordSubject) handleMessageError(m *discordgo.Message, event string, err error) {
	d.handleError(m.Author.Username, m.Content, event, err)
}

func (d *DiscordSubject) handleInteractionError(i *discordgo.InteractionCreate, event string, err error) {
	inputAsString := ""
	if i != nil && i.Type == discordgo.InteractionApplicationCommand {
		cmdData := i.ApplicationCommandData()
		inputAsString = cmdData.Name
		for _, val := range cmdData.Options {
			inputAsString = fmt.Sprintf("%s %s", inputAsString, formatOptionValue(val))
		}
	}

	d.handleError(interactionUsername(i), inputAsString, event, err)
}

func (d *DiscordSubject) handleError(username string, fullMessage string, event string, err error) {
	report := fmt.Sprintf("Error when executing discord message: %s. User was: %s. Error was: %s. Error occured when: %s", fullMessage, username, err, event)
	log.Println(report)

	for _, channelID := range d.channelIDsToReportErrorsTo {
		_, sendErr := d.discord.ChannelMessageSend(channelID, report)
		if sendErr != nil {
			log.Printf("Error when reporting error to channel %s: %v", channelID, sendErr)
		}
	}
}
