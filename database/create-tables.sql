
START TRANSACTION;

DROP DATABASE IF EXISTS vinyl;
CREATE DATABASE vinyl;

USE vinyl;


-- ------------------------------------ User ------------------------------------
DROP TABLE IF EXISTS `user`;
CREATE TABLE `user` (
	id 	  	   int(11)  	AUTO_INCREMENT NOT NULL,
	name  	   varchar(255) 			   NOT NULL,
	username   varchar(255) 			   NOT NULL,
	email 	   varchar(255)				   NOT NULL,
	role 	   enum('user','admin') 	   NOT NULL,
	created_at datetime 				   NOT NULL DEFAULT CURRENT_TIMESTAMP,
	updated_at datetime 				   NOT NULL DEFAULT CURRENT_TIMESTAMP,
	PRIMARY KEY(`id`)
);
INSERT INTO user 
	(name, username, email, role, created_at, updated_at) 
VALUES
	('Bernardo Azevedo', 'bernardo', 'admin@admin.com', 'admin', NOW(), NOW());
-- ------------------------------------ User ------------------------------------


-- ------------------------------------ API Keys ------------------------------------
DROP TABLE IF EXISTS `api_keys`;
CREATE TABLE `api_keys` (
	id 	 	 int(11) 	  AUTO_INCREMENT NOT NULL,
	user   	 int(11) 	  				 NOT NULL,
	api_key    varchar(255) 				 NOT NULL,
	created_at datetime 	  				 NOT NULL DEFAULT CURRENT_TIMESTAMP,
	updated_at datetime 	  				 NOT NULL DEFAULT CURRENT_TIMESTAMP,
	expires_at datetime 	  				 NOT NULL,
	PRIMARY KEY(`id`)
);
ALTER TABLE `api_keys`
	ADD KEY `fk_apiKeys_user` (`user`),
	ADD CONSTRAINT `fk_apiKeys_user` FOREIGN KEY (`user`) REFERENCES `api_keys` (`id`) ON UPDATE CASCADE;
-- ------------------------------------ API Keys ------------------------------------


-- ------------------------------------ Artist ------------------------------------
DROP TABLE IF EXISTS artist;
CREATE TABLE artist (
	id   int(11)      AUTO_INCREMENT NOT NULL,
	name varchar(255)                NOT NULL,
	PRIMARY KEY (`id`)
);

INSERT INTO artist
	(name)
VALUES
	('Leonardo'),
	('Furacão 2000'),
	('Calcinha Preta');
-- ------------------------------------ Artist ------------------------------------


-- ------------------------------------ Album ------------------------------------
DROP TABLE IF EXISTS album;
CREATE TABLE album (
	id     int(11)      AUTO_INCREMENT NOT NULL,
	title  varchar(128)                NOT NULL,
	artist int(11)                     NOT NULL,
	price  DECIMAL(5,2)                NOT NULL,
	PRIMARY KEY (`id`)
);
ALTER TABLE `album`
	ADD KEY `fk_album_artist` (`artist`),
	ADD CONSTRAINT `fk_album_artist` FOREIGN KEY (`artist`) REFERENCES `artist` (`id`) ON UPDATE CASCADE;

INSERT INTO album
	(title, artist, price)
VALUES
	('Coletânea Sertanejo',   1, 56.99),
	('As Melhores 2000',      2, 63.99),
	('O Tempo Passa Devagar', 3, 17.99);
-- ------------------------------------ Album ------------------------------------


-- ------------------------------------ Music ------------------------------------
DROP TABLE IF EXISTS music;
CREATE TABLE music (
	id     int(11)      AUTO_INCREMENT NOT NULL,
	title  varchar(128)                NOT NULL,
	album  int(11)                     NOT NULL,
	PRIMARY KEY (`id`)
);
ALTER TABLE `music`
	ADD KEY `fk_music_album` (`album`),
	ADD CONSTRAINT `fk_music_album` FOREIGN KEY (`album`) REFERENCES `album` (`id`) ON UPDATE CASCADE;

INSERT INTO music
	(title, album)
VALUES
	('É Por Você Que Canto', 1),
	('Rap da Princesa',      2),
	('Hoje à Noite', 		 3);
-- ------------------------------------ Music ------------------------------------

COMMIT;