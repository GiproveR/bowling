package main

import (
	"sync"
	"testing"
	"time"
)

func Test(t *testing.T) {
	var wg sync.WaitGroup
	var wgScoreboard sync.WaitGroup

	clients := make(chan Client)
	tracks := make(chan Track, 2)
	events := make(chan Event, 1000)

	for i := 0; i < 2; i++ {
		tracks <- Track{
			ID:         i,
			tracksChan: tracks,
		}
	}

	wgScoreboard.Add(1)
	stats := Stats{}
	go Scoreboard(events, &wgScoreboard, &stats)
	go Dispatcher(clients, tracks, events, &wg)

	wg.Add(7)
	//Доиграет
	clients <- Client{
		ID:           0,
		booking_time: 5,
		waiting_time: time.After(time.Duration(10) * time.Second),
	}
	//Доиграет
	clients <- Client{
		ID:           1,
		booking_time: 5,
		waiting_time: time.After(time.Duration(10) * time.Second),
	}
	//Уйдёт
	clients <- Client{
		ID:           0,
		booking_time: 5,
		waiting_time: time.After(time.Duration(1) * time.Second),
	}
	//Дождётся и доиграет
	clients <- Client{
		ID:           0,
		booking_time: 20,
		waiting_time: time.After(time.Duration(10) * time.Second),
	}
	time.Sleep(time.Duration(7) * time.Second)
	//Доиграет
	clients <- Client{
		ID:           0,
		booking_time: 10,
		waiting_time: time.After(time.Duration(10) * time.Second),
	}
	//Уйдёт
	clients <- Client{
		ID:           0,
		booking_time: 5,
		waiting_time: time.After(time.Duration(1) * time.Second),
	}
	//Уйдёт
	clients <- Client{
		ID:           0,
		booking_time: 5,
		waiting_time: time.After(time.Duration(1) * time.Second),
	}

	wg.Wait()
	close(events)
	wgScoreboard.Wait()

	if stats.playingClients != 0 {
		t.Errorf("Играющих игроков должно быть 0! Играют: %d", stats.playingClients)
	}

	if stats.waitingClients != 0 {
		t.Errorf("Ождиающих игроков должно быть 0! Ожидают: %d", stats.waitingClients)
	}

	if stats.totalClients != (stats.gameEnded + stats.leavingClients) {
		t.Errorf("Неверные подсчёты! Всего пришло: %d, Подсчитано: %d", stats.totalClients, stats.gameEnded+stats.leavingClients)
	}

	if stats.leavingClients != 3 {
		t.Errorf("Ушедших игроков должно быть 3! Ушли: %d", stats.leavingClients)
	}

	if stats.gameEnded != 4 {
		t.Errorf("Закончивших игру клиентов должно быть 4! Закончили игру: %d", stats.gameEnded)
	}
}
