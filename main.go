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

type Event struct {
	action string
}

func (track Track) startGame(player Client, events chan Event, wg *sync.WaitGroup) {
	events <- Event{action: "StartGame"}
	time.Sleep(time.Second * time.Duration(player.booking_time))
	events <- Event{action: "EndGame"}
	track.tracksChan <- track
	defer wg.Done()
}

func Dispatcher(clients chan Client, tracks chan Track, events chan Event, wg *sync.WaitGroup) {
	clientsQueue := []Client{}
	freeTracks := []Track{}
	for {
		if len(clientsQueue) > 0 && len(freeTracks) > 0 {
			client := clientsQueue[0]
			clientsQueue = clientsQueue[1:]

			select {
			case <-client.waiting_time:
				wg.Done()
				events <- Event{action: "Leaving"}
				continue
			default:
				track := freeTracks[0]
				freeTracks = freeTracks[1:]

				go track.startGame(client, events, wg)
			}
		}

		if clients == nil && len(clientsQueue) == 0 {
			return
		}

		select {
		case client, active := <-clients:
			if !active {
				clients = nil
				continue
			}
			clientsQueue = append(clientsQueue, client)
			events <- Event{action: "NewClient"}
		case track := <-tracks:
			freeTracks = append(freeTracks, track)
		}
	}
}

type Stats struct {
	totalClients, waitingClients, leavingClients, playingClients, gameEnded int
}

func Scoreboard(events chan Event, wgScoreboard *sync.WaitGroup, stats *Stats) {
	for event := range events {
		switch event.action {
		case "Leaving":
			//Клиент ушёл
			stats.waitingClients--
			stats.leavingClients++
		case "StartGame":
			//Игра на дорожке началась
			stats.waitingClients--
			stats.playingClients++
		case "EndGame":
			//Игра закончилась
			stats.playingClients--
			stats.gameEnded++
		case "NewClient":
			//Новый клиент в очереди
			stats.totalClients++
			stats.waitingClients++
		}

		// fmt.Printf("\n-------------------------------- ТАБЛО --------------------------------\n")
		// fmt.Printf("Клиентов за сегодня: | В очереди: | Играют: | Ушли: | Завершили игру: |\n")
		// fmt.Printf("%20d | %10d | %7d | %5d | %16d|\n", stats.totalClients, stats.waitingClients, stats.playingClients, stats.leavingClients, stats.gameEnded)
		// fmt.Printf("-----------------------------------------------------------------------\n")
	}
	wgScoreboard.Done()
}

func main() {
	var wg sync.WaitGroup
	var wgScoreboard sync.WaitGroup

	fmt.Println("Боулинг-центр")
	clients := make(chan Client)
	tracks := make(chan Track, pull)
	events := make(chan Event, 1000)

	for i := 0; i < pull; i++ {
		tracks <- Track{
			ID:         i,
			tracksChan: tracks,
		}
	}

	wgScoreboard.Add(1)
	stats := Stats{}
	go Scoreboard(events, &wgScoreboard, &stats)
	go Dispatcher(clients, tracks, events, &wg)

	finish := time.After(15 * time.Second)
	clientId := 1

Clients_flow:
	for {
		select {
		case <-finish:
			close(clients)
			break Clients_flow
		default:
			//Получаем клиента с id, со случайным временем игры, со случайным временем ожидания
			wg.Add(1)
			clients <- Client{
				ID:           clientId,
				booking_time: rand.IntN(5) + 1,
				waiting_time: time.After(time.Duration(rand.IntN(5)+2) * time.Second),
			}
			clientId++
			time.Sleep(time.Duration(rand.IntN(2)) * time.Second)
		}
	}

	wg.Wait()
	close(events)
	wgScoreboard.Wait()

	fmt.Printf("\n-------------------------------- ТАБЛО --------------------------------\n")
	fmt.Printf("Клиентов за сегодня: | В очереди: | Играют: | Ушли: | Завершили игру: |\n")
	fmt.Printf("%20d | %10d | %7d | %5d | %16d|\n", stats.totalClients, stats.waitingClients, stats.playingClients, stats.leavingClients, stats.gameEnded)
	fmt.Printf("-----------------------------------------------------------------------\n")
}
