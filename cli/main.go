package main

import (
	"log"
	"os"

	"example.com/vinyl/internal/album"
	"example.com/vinyl/internal/artist"
	"example.com/vinyl/internal/database"
	"example.com/vinyl/internal/role"
	"example.com/vinyl/internal/user"
	"github.com/joho/godotenv"
)

func main() {
	log.SetPrefix("main: ")
	log.SetFlags(0)

	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	err = database.Connect()
	if err != nil {
		log.Fatal("Error connecting to database")
	}

	arguments := os.Args

	command := arguments[1]
	switch command {
	case "create-tables":
		err := createTables()
		if err != nil {
			log.Fatal("Error at " + command + ": " + err.Error())
		}
	case "seed-database":
		err := seedDatabase()
		if err != nil {
			log.Fatal("Error at " + command + ": " + err.Error())
		}
	default:
		log.Fatal("Command not found")
	}
}

func createTables() error {
	db := database.GetDB()

	tableRole := `
		CREATE TABLE role (
			id 			int(11) 		AUTO_INCREMENT	NOT NULL,
			name 		varchar(255) 					NOT NULL,
			created_at 	datetime 				   		NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at 	datetime 				   		NOT NULL DEFAULT CURRENT_TIMESTAMP,
			PRIMARY KEY(id)
		);`
	_, err := db.Exec(tableRole)
	if err != nil {
		return err
	}

	tableUser := `
		CREATE TABLE user (
			id 	  	   int(11)  	AUTO_INCREMENT NOT NULL,
			name  	   varchar(255) 			   NOT NULL,
			username   varchar(255) 			   NOT NULL,
			email 	   varchar(255)				   NOT NULL,
			password   varchar(255) 			   NOT NULL,
			role 	   int(11)				 	   NOT NULL,
			created_at datetime 				   NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at datetime 				   NOT NULL DEFAULT CURRENT_TIMESTAMP,
			PRIMARY KEY(id),
			CONSTRAINT fk_user_role FOREIGN KEY (role) REFERENCES role(id) ON UPDATE CASCADE
		);`
	_, err = db.Exec(tableUser)
	if err != nil {
		return err
	}

	tableArtist := `
		CREATE TABLE artist (
			id   int(11)      AUTO_INCREMENT NOT NULL,
			name varchar(255)                NOT NULL,
			PRIMARY KEY (id)
		);`
	_, err = db.Exec(tableArtist)
	if err != nil {
		return err
	}

	tableAlbum := `
		CREATE TABLE album (
			id     int(11)      AUTO_INCREMENT NOT NULL,
			title  varchar(128)                NOT NULL,
			artist int(11)                     NOT NULL,
			price  DECIMAL(5,2)                NOT NULL,
			PRIMARY KEY (id),
			CONSTRAINT fk_album_artist FOREIGN KEY (artist) REFERENCES artist(id) ON UPDATE CASCADE
		);`
	_, err = db.Exec(tableAlbum)
	if err != nil {
		return err
	}

	tableMusic := `
		CREATE TABLE music (
			id     int(11)      AUTO_INCREMENT NOT NULL,
			title  varchar(128)                NOT NULL,
			album  int(11)                     NOT NULL,
			PRIMARY KEY (id),
			CONSTRAINT fk_music_album FOREIGN KEY (album) REFERENCES album (id) ON UPDATE CASCADE
		);`
	_, err = db.Exec(tableMusic)
	if err != nil {
		return err
	}

	return nil
}

func seedDatabase() error {
	roles := []role.Role{
		{Name: "Admin"},
		{Name: "User"},
	}
	for _, eachRole := range roles {
		_, err := role.PostRole(eachRole)
		if err != nil {
			return err
		}
	}

	users := []user.User{
		{
			Name:     "Bernardo Azevedo",
			Username: "bernardo",
			Email:    "admin@admin.com",
			Password: "123bernardo",
			Role:     "1",
		},
		{
			Name:     "User",
			Username: "user",
			Email:    "user@user.com",
			Password: "user",
			Role:     "2",
		},
	}
	for _, eachUser := range users {
		_, err := user.PostUser(eachUser)
		if err != nil {
			return err
		}
	}

	artists := []artist.Artist{
		{Name: "Leonardo"},
		{Name: "Furacão 2000"},
		{Name: "Calcinha Preta"},
	}
	for _, eachArtist := range artists {
		_, err := artist.PostArtist(eachArtist)
		if err != nil {
			return err
		}
	}

	albums := []album.Album{
		{
			Title:  "Leonardo",
			Artist: 1,
			Price:  56.99,
		},
		{
			Title:  "As Melhores 2000",
			Artist: 2,
			Price:  63.99,
		},
		{
			Title:  "O Tempo Passa Devagar",
			Artist: 3,
			Price:  17.99,
		},
	}
	for _, eachAlbum := range albums {
		_, err := album.PostAlbum(eachAlbum)
		if err != nil {
			return err
		}
	}

	// musics := []music.Music{
	// 	{
	// 		Title:  "É Por Você Que Canto",
	// 		Artist: 1,
	// 	},
	// 	{
	// 		Title:  "Rap da Princesa",
	// 		Artist: 2,
	// 	},
	// 	{
	// 		Title:  "Hoje à Noite",
	// 		Artist: 3,
	// 	},
	// }
	// for _, eachMusic := range musics {
	// 	_, err := music.PostMusic(eachMusic)
	// 	if err != nil {
	// 		return err
	// 	}
	// }
	return nil
}
