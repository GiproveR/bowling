package main

import (
	"fmt"
	"time"
)

const (
	pull = 5
)

type Client struct {
	ID           int
	booking_time int
}

type Track struct {
	ID         int
	tracksChan chan Track
}

func (track Track) startGame(player Client) {
	fmt.Printf("На дорожке %d клиент %d начал игру\n", track.ID, player.ID)
	time.Sleep(time.Second * time.Duration(player.booking_time))
	fmt.Printf("На дорожке %d клиент %d закончил игру\n", track.ID, player.ID)
	track.tracksChan <- track
}

func Dispatcher(clients chan Client, tracks chan Track) {
	for {
		client := <-clients
		track := <-tracks

		go track.startGame(client)
	}
}

func Scoreboard() {}

func main() {

	fmt.Println("Боулинг-центр")
	clients := make(chan Client)
	tracks := make(chan Track, 5)

	for i := 0; i < pull; i++ {
		tracks <- Track{i, tracks}
	}

	go Dispatcher(clients, tracks)

	clients <- Client{1, 2}
	clients <- Client{2, 6}
	clients <- Client{3, 4}
	clients <- Client{4, 10}
	clients <- Client{5, 10}
	clients <- Client{6, 10}
	clients <- Client{7, 10}
	clients <- Client{8, 10}
	time.Sleep(15 * time.Second)
}
