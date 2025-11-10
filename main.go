package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/bwmarrin/discordgo"
	"github.com/joho/godotenv"
)

// Struktur für die API-Antwort
type server_status struct {
	Online bool `json:"online"`
}
type DeepServerStatus struct {
	Players struct {
		Status struct {
			Online bool `json:"online"`
		} `json:"status"`
	} `json:"stats"`
}

func check_online(ip string) string {
	addr := "https://api.mcsrvstat.us/3/" + ip
	log.Println("Checking online ", addr)
	resp, err := http.Get("https://api.mcsrvstat.us/3/" + ip)
	log.Println(ip)
	if err != nil {
		log.Println("API-Fehler:", err)
		return "Fehler: Konnte den Server-Status nicht abrufen."
	}
	defer resp.Body.Close()

	var s server_status
	if err := json.NewDecoder(resp.Body).Decode(&s); err != nil {
		log.Println("JSON-Decode-Fehler:", err)
		return "Fehler: Server-Antwort konnte nicht gelesen werden."
	}

	if s.Online {
		return fmt.Sprintf("Der Server **%s** ist online! ✅", ip)
	} else {
		return fmt.Sprintf("Der Server **%s** ist offline. ❌", ip)
	}
}

var commands = []*discordgo.ApplicationCommand{
	{
		Name:        "status",
		Description: "Prüft den Status eines Minecraft-Servers",
		Options: []*discordgo.ApplicationCommandOption{
			{
				Type:        discordgo.ApplicationCommandOptionString,
				Name:        "server-ip",
				Description: "Die IP-Adresse des Servers (z.B. hypixel.net)",
				Required:    true,
			},
		},
	},
	{
		Name:        "ping",
		Description: "Ein einfacher Ping-Test",
	},
}
var commandHandlers = map[string]func(s *discordgo.Session, i *discordgo.InteractionCreate){
	"status": func(s *discordgo.Session, i *discordgo.InteractionCreate) {
		// Optionen auslesen
		options := i.ApplicationCommandData().Options
		optionMap := make(map[string]*discordgo.ApplicationCommandInteractionDataOption, len(options))
		for _, opt := range options {
			optionMap[opt.Name] = opt
		}

		// Standard-IP, falls keine angegeben wird (sollte durch 'Required: true' nicht passieren)
		ip := "hypixel.net"
		if opt, ok := optionMap["server-ip"]; ok {
			ip = opt.StringValue()
		}

		// Sofort antworten, dass wir prüfen (um Timeouts zu vermeiden)
		s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
			Type: discordgo.InteractionResponseDeferredChannelMessageWithSource,
		})

		// Status prüfen
		message := check_online(ip)

		// Antwort aktualisieren
		s.InteractionResponseEdit(i.Interaction, &discordgo.WebhookEdit{
			Content: &message,
		})
	},
	"ping": func(s *discordgo.Session, i *discordgo.InteractionCreate) {
		s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
			Type: discordgo.InteractionResponseChannelMessageWithSource,
			Data: &discordgo.InteractionResponseData{
				Content: "Pong! 🏓",
			},
		})
	},
}

func main() {
	// .env laden
	err := godotenv.Load()
	if err != nil {
		log.Println("Info: Keine .env Datei gefunden, nutze Umgebungsvariablen.")
	}

	token := os.Getenv("DISCORD_TOKEN")
	if token == "" {
		log.Fatal("Fehler: DISCORD_TOKEN ist nicht gesetzt.")
	}

	flag.Parse()
	s, err := discordgo.New("Bot " + token)
	if err != nil {
		log.Fatalf("Fehler beim Erstellen der Session: %v", err)
	}
	s.AddHandler(func(s *discordgo.Session, i *discordgo.InteractionCreate) {
		if h, ok := commandHandlers[i.ApplicationCommandData().Name]; ok {
			h(s, i)
		}
	})
	if err := s.Open(); err != nil {
		log.Fatalf("Konnte Verbindung nicht öffnen: %v", err)
	}
	defer s.Close()
	log.Println("Bot ist eingeloggt als", s.State.User.String())
	log.Println("Registriere Befehle...")
	registeredCommands := make([]*discordgo.ApplicationCommand, len(commands))
	for i, v := range commands {
		cmd, err := s.ApplicationCommandCreate(s.State.User.ID, "", v)
		if err != nil {
			log.Panicf("Konnte Befehl '%v' nicht registrieren: %v", v.Name, err)
		}
		registeredCommands[i] = cmd
	}
	log.Println("Alle Befehle erfolgreich registriert!")
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	<-stop
	log.Println("Fahre herunter und lösche Befehle...")
	for _, v := range registeredCommands {
		err := s.ApplicationCommandDelete(s.State.User.ID, "", v.ID)
		if err != nil {
			log.Printf("Konnte Befehl '%v' nicht löschen: %v", v.Name, err)
		}
	}
	log.Println("Bot erfolgreich beendet.")
}
