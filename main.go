package main

import (
	"fmt"
	"math/rand/v2"
	"sync"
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

func (track Track) startGame(player Client, wg *sync.WaitGroup) {
	fmt.Printf("На дорожке %d клиент %d начал игру\n", track.ID, player.ID)
	time.Sleep(time.Second * time.Duration(player.booking_time))
	fmt.Printf("На дорожке %d клиент %d закончил игру\n", track.ID, player.ID)
	track.tracksChan <- track
	defer wg.Done()
}

func Dispatcher(clients chan Client, tracks chan Track, wg *sync.WaitGroup) {
	clientsQueue := []Client{}
	freeTracks := []Track{}
	for {
		select {
		case client := <-clients:
			clientsQueue = append(clientsQueue, client)
		case track := <-tracks:
			freeTracks = append(freeTracks, track)
		}

		if len(clientsQueue) > 0 && len(freeTracks) > 0 {
			track, client := freeTracks[0], clientsQueue[0]
			freeTracks, clientsQueue = freeTracks[1:], clientsQueue[1:]

			wg.Add(1)
			go track.startGame(client, wg)
		}
	}
}

func Scoreboard() {}

func main() {
	var wg sync.WaitGroup

	fmt.Println("Боулинг-центр")
	clients := make(chan Client)
	tracks := make(chan Track, 5)

	for i := 0; i < pull; i++ {
		tracks <- Track{i, tracks}
	}

	go Dispatcher(clients, tracks, &wg)

	// clients <- Client{1, 2}
	// clients <- Client{2, 6}
	// clients <- Client{3, 4}
	// clients <- Client{4, 7}
	// clients <- Client{5, 7}
	// clients <- Client{6, 2}
	// clients <- Client{7, 2}
	// clients <- Client{8, 2}
	// time.Sleep(10 * time.Second)

	finish := time.After(15 * time.Second)
	clientId := 1

Clients_flow:
	for {
		select {
		case <-finish:
			break Clients_flow
		default:
			clients <- Client{clientId, rand.IntN(5) + 1}
			clientId++
			time.Sleep(time.Duration(rand.IntN(2)) * time.Second)
		}
	}

	fmt.Printf("КОЛИЧЕСТВО КЛИЕНТОВ: %d\n", clientId-1)
	wg.Wait()
}
