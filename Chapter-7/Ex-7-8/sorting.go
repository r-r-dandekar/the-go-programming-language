// TODO:
// 	Compare this approach with repeated sorting using sort.Stable.

package main

import (
	"cmp"
	"fmt"
	"os"
	"slices"
	"sort"
	"text/tabwriter"
	"time"
)

type Track struct {
	Title  string
	Artist string
	Album  string
	Year   int
	Length time.Duration
}

type TrackField int

const (
	Title TrackField = iota
	Artist
	Album
	Year
	Length
)

var tracks = []*Track{
	{"Go", "Delilah", "From the Roots Up", 2012, length("3m38s")},
	{"Go", "Moby", "Moby", 1992, length("3m37s")},
	{"Go Ahead", "Alicia Keys", "As I Am", 2007, length("4m36s")},
	{"Ready 2 Go", "Martin Solveig", "Smash", 2011, length("4m24s")},
}

func length(s string) time.Duration {
	d, err := time.ParseDuration(s)
	if err != nil {
		panic(s)
	}
	return d
}
func printTracks(tracks []*Track) {
	const format = "%v\t%v\t%v\t%v\t%v\t\n"
	tw := new(tabwriter.Writer).Init(os.Stdout, 0, 8, 2, ' ', 0)
	fmt.Fprintf(tw, format, "Title", "Artist", "Album", "Year", "Length")
	fmt.Fprintf(tw, format, "-----", "------", "-----", "----", "------")
	for _, t := range tracks {
		fmt.Fprintf(tw, format, t.Title, t.Artist, t.Album, t.Year, t.Length)
	}
	tw.Flush() // calculate column widths and print table
}

type trackSort struct {
	t        []*Track
	fieldPri []TrackField
}

func (x trackSort) Len() int      { return len(x.t) }
func (x trackSort) Swap(i, j int) { x.t[i], x.t[j] = x.t[j], x.t[i] }

func (x trackSort) Less(i, j int) bool {
	for _, field := range x.fieldPri {
		result := 0
		switch field {
		case Title:
			result = cmp.Compare(x.t[i].Title, x.t[j].Title)
		case Artist:
			result = cmp.Compare(x.t[i].Artist, x.t[j].Artist)
		case Album:
			result = cmp.Compare(x.t[i].Album, x.t[j].Album)
		case Year:
			result = cmp.Compare(x.t[i].Year, x.t[j].Year)
		case Length:
			result = cmp.Compare(x.t[i].Length, x.t[j].Length)
		}
		if result != 0 {
			return result < 0
		}
	}
	return false
}

func (x trackSort) setPriority(tf TrackField) {
	idx := slices.Index(x.fieldPri, tf)
	if idx <= 0 {
		panic(fmt.Sprintf("invalid track field: %v", tf))
	}

	copy(x.fieldPri[1:idx+1], x.fieldPri[:idx])
	x.fieldPri[0] = tf
}

func NewTrackSort(tracks []*Track) trackSort {
	fieldPri := []TrackField{Title, Album, Artist, Year, Length}
	ts := trackSort{tracks, fieldPri}
	return ts
}

func main() {
	ts := NewTrackSort(tracks)
	sort.Sort(ts)
	printTracks(tracks)
	ts.setPriority(Year)
	ts.setPriority(Title)
	sort.Sort(ts)
	printTracks(tracks)
}
