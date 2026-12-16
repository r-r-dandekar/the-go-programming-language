package main

import (
	"fmt"
	"html/template"
	"log"
	"net/http"
	"sort"
	"time"
)

var tracks = []*Track{
	{"Go", "Delilah", "From the Roots Up", 2012, length("3m38s")},
	{"Go", "Moby", "Moby", 1992, length("3m37s")},
	{"Go Ahead", "Alicia Keys", "As I Am", 2007, length("4m36s")},
	{"Ready 2 Go", "Martin Solveig", "Smash", 2011, length("4m24s")},
}

var ts trackSort

func main() {
	ts = NewTrackSort(tracks)
	http.HandleFunc("/", mainPage)
	http.HandleFunc("/sortby", sortBy)
	address := "localhost:8000"
	fmt.Printf("Starting server at: http://%s\n", address)
	log.Fatal(http.ListenAndServe(address, nil))
}
func mainPage(w http.ResponseWriter, r *http.Request) {
	if err := mainTemplate.Execute(w, nil); err != nil {
		log.Fatal(err)
	}
}
func sortBy(w http.ResponseWriter, r *http.Request) {
	clicked := r.URL.Query().Get("clicked")
	if clicked == "" {
		http.Error(w, "missing 'clicked' query parameter", http.StatusBadRequest)
		return
	}
	var tf TrackField
	switch clicked {
	case "title":
		tf = Title
	case "artist":
		tf = Artist
	case "album":
		tf = Album
	case "year":
		tf = Year
	case "length":
		tf = Length
	default:
		log.Fatal("error: table column ", clicked, " not in backend column list")
	}
	ts.setPriority(tf)
	sort.Sort(ts)

	if err := rowsTemplate.Execute(w, tracks); err != nil {
		log.Fatal(err)
	}
}

var mainTemplate = template.Must(template.ParseFiles("templates/index.html"))
var rowsTemplate = template.Must(
	template.New("tracks_rows.html").
		Funcs(template.FuncMap{
			"formatDuration": formatDuration,
		}).
		ParseFiles("templates/tracks_rows.html"),
)

func formatDuration(d time.Duration) string {
	d = d.Round(time.Second)
	totalSeconds := int(d.Seconds())
	hours := totalSeconds / 3600
	minutes := (totalSeconds % 3600) / 60
	seconds := totalSeconds % 60

	if hours > 0 {
		return fmt.Sprintf("%d:%02d:%02d", hours, minutes, seconds)
	}
	return fmt.Sprintf("%d:%02d", minutes, seconds)
}
