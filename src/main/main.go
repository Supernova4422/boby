// package main runs a bot.
package main

import (
	"log"
	"os"
	"os/signal"
	"path"
	"syscall"

	"github.com/BKrajancic/boby/m/v2/src/config"
	"github.com/BKrajancic/boby/m/v2/src/service/discordservice"
	"github.com/BKrajancic/boby/m/v2/src/storage"
)

func main() {
	log.SetOutput(os.Stdout)

	exampleDir := "example"
	if len(os.Args) == 1 {
		log.Panicf("missing argument")
	}

	folder := os.Args[1]
	_, err := os.Stat(folder)
	if os.IsNotExist(err) {
		panic(err)
	}

	storage, err := loadGobStorage(path.Join(folder, "storage.gob"))
	if err != nil {
		panic(err)
	}
	prefix := "!"
	err = storage.SetDefaultGuildValue("prefix", prefix)
	if err != nil {
		log.Panicf("An error occurred when setting the default guild value prefix. %s", err)
	}

	commands, err := config.ConfiguredBot(folder, &storage)
	if err != nil {
		if exampleErr := config.MakeExampleDir(exampleDir); exampleErr != nil {
			log.Panicf("An error occurred when loading the configuration files (%s), and also when creating an example: %s", err, exampleErr)
		}
		log.Panicf("An error occurred when loading the configuration files: %s", err)
	}

	discordConfig := resolveDiscordConfigPath(folder)
	discordSubject, _, discord, err := discordservice.NewDiscords(discordConfig)
	if err != nil {
		log.Panicf("An error occurred when loading discord: %s", err)
	}

	err = discord.UpdateGameStatus(0, "Bot is reloading...")
	if err != nil {
		log.Println("Unable to set the game status", err)
	}

	defer discordSubject.Close() // Cleanly close down the Discord session.
	discordSubject.SetStorage(&storage)

	for i := range commands {
		discordSubject.Register(commands[i])
	}

	err = discordSubject.Load()
	if err != nil {
		log.Fatalf("Unable to load DiscordSubject, exiting. Err: %s", err)
	}

	discordSubject.UnloadUselessCommands()

	err = discord.UpdateGameStatus(0, "/help")
	if err != nil {
		log.Println("Unable to set the game status", err)
	}

	log.Println("bot has loaded")

	sc := make(chan os.Signal, 1)
	signal.Notify(sc, syscall.SIGINT, syscall.SIGTERM, os.Interrupt)
	<-sc
}

// resolveDiscordConfigPath prefers bot_config.json (which avoids colliding with
// Home Assistant Supervisor's config.json add-on metadata scanner) and falls back
// to legacy config.json when present.
func resolveDiscordConfigPath(folder string) string {
	preferred := path.Join(folder, "bot_config.json")
	if _, err := os.Stat(preferred); err == nil {
		return preferred
	}
	legacy := path.Join(folder, "config.json")
	if _, err := os.Stat(legacy); err == nil {
		return legacy
	}
	return preferred
}

// loadGobStorage loads a file used for storage.
// If the file doesn't exist, a file is created atomically and used.
func loadGobStorage(filepath string) (storage.Storage, error) {
	return storage.LoadFromFile(filepath)
}
