package main

import (
	"fmt"
	"math/rand"
	"strconv"
)

type Playlist struct {
	songs         []Song
	songsCount    int
	currentSongId int
}

type Song struct {
	name       string
	artistName string
}

func (p *Playlist) AddToEnd(s Song) {
	p.songs = append(p.songs, s)
	p.songsCount++
}

func (p *Playlist) AddAfterCurrent(s Song) {
	beforeCurrent := p.songs[:p.currentSongId+1]
	afterCurrent := p.songs[p.currentSongId+1:]

	newSongs := make([]Song, 0, 0)
	newSongs = append(newSongs, beforeCurrent...)
	newSongs = append(newSongs, s)
	newSongs = append(newSongs, afterCurrent...)

	p.songs = newSongs
	p.songsCount++
}

func (p *Playlist) MoveSong(from, to int) {
	tempSong := p.songs[from]
	p.songs = append(p.songs[:from], p.songs[from+1:]...)

	beforePlace := p.songs[:to]
	afterPlace := p.songs[to:]

	newSongs := make([]Song, 0, 0)
	newSongs = append(newSongs, beforePlace...)
	newSongs = append(newSongs, tempSong)
	newSongs = append(newSongs, afterPlace...)

	p.songs = newSongs
}

func (p *Playlist) ShuffleSongs(limit int) {

	end := p.currentSongId + 1 + limit
	if end > len(p.songs) {
		end = len(p.songs)
	}
	tempSongs := p.songs[p.currentSongId:end]

	remainingSongs := make([]Song, 0)
	remainingSongs = append(remainingSongs, p.songs[:p.currentSongId]...)
	remainingSongs = append(remainingSongs, p.songs[end:]...)

	rand.Shuffle(len(remainingSongs), func(i, j int) {
		remainingSongs[i], remainingSongs[j] = remainingSongs[j], remainingSongs[i]
	})

	newSongs := make([]Song, 0, 0)
	newSongs = append(newSongs, tempSongs...)
	newSongs = append(newSongs, remainingSongs...)

	p.songs = newSongs
	p.currentSongId = 0
}

func main() {
	// testSong := Song{
	// 	"testSong",
	// 	"testArtist",
	// }

	// testSong2 := Song{
	// 	"testSong2",
	// 	"testArtist2",
	// }

	testPlaylist := Playlist{
		[]Song{},
		0,
		0,
	}

	for i := 0; i < 10; i++ {

		testSong3 := Song{
			strconv.Itoa(i),
			"testArtist3",
		}

		testPlaylist.AddToEnd(testSong3)
	}

	testPlaylist.MoveSong(9, 0)

	// testPlaylist.AddToEnd(testSong2)
	// testPlaylist.AddAfterCurrent(testSong)

	fmt.Println(testPlaylist)

	testPlaylist.ShuffleSongs(2)

	fmt.Println(testPlaylist)
}
