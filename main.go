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
	waiting_time <-chan time.Time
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
			client := clientsQueue[0]
			clientsQueue = clientsQueue[1:]

			select {
			case <-client.waiting_time:
				fmt.Printf("Клиент %d ушёл\n", client.ID)
				wg.Done()
				continue
			default:
				track := freeTracks[0]
				freeTracks = freeTracks[1:]

				go track.startGame(client, wg)
			}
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

	finish := time.After(15 * time.Second)
	clientId := 1

Clients_flow:
	for {
		select {
		case <-finish:
			break Clients_flow
		default:
			//Получаем клиента с id, со случайным временем игры, со случайным временем ожидания
			wg.Add(1)
			clients <- Client{clientId, rand.IntN(5) + 1, time.After(time.Duration(rand.IntN(5)+2) * time.Second)}
			clientId++
			time.Sleep(time.Duration(rand.IntN(2)) * time.Second)
		}
	}

	wg.Wait()
	fmt.Printf("КОЛИЧЕСТВО КЛИЕНТОВ: %d\n", clientId-1)
}
