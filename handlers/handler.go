package handlers
import (
	"net/http"
	"path"
	"regexp"
	"strconv"
	"strings"
	"text/template"
)
// error struc
type err struct {
	ErrorNumber      int
	ErrorData        string
	ErrorDescription string
}
// Display the artists whose did concert in the specific date
func DateDetails(w http.ResponseWriter, r *http.Request) {
	input := strings.ToLower(r.URL.Query()["date"][0])
	if len(input) != 0 {
		input = input[1:]
	}
	var concernedArtists []MyArtist
	var artistsIndex []int
	var err error
	tmpl, err := template.ParseFiles("./templates/datedetails.html")
	if err != nil {
		ErrorHandler(500, w, r)
		return
	}
	err = GetArtistData()
	if err != nil {
		ErrorHandler(500, w, r)
		return
	}
	err = GetDatesData()
	if err != nil {
		ErrorHandler(500, w, r)
		return
	}
	for index, value := range Dates.Index {
		for _, date := range value.Dates {
			if strings.Contains(strings.ToLower(date), input) {
				artistsIndex = append(artistsIndex, index)
			}
		}
	}
	concernedArtists = getConcernedArtist(artistsIndex, Artist)
	if len(concernedArtists) == 0 {
		SearchNotFoundHandler(w, r)
		return
	}
	err = tmpl.Execute(w, concernedArtists)
	if err != nil {
		ErrorHandler(500, w, r)
	}
}
// geting artists these are concerned by the search
func getConcernedArtist(artistsIndex []int, Artist []MyArtist) []MyArtist {
	var concernedArtists []MyArtist
	for _, index := range artistsIndex {
		for i, value := range Artist {
			if i == index {
				concernedArtists = append(concernedArtists, value)
				continue
			}
		}
	}
	return concernedArtists
}
// Display the artists did concert in the specific location
func LocDetails(w http.ResponseWriter, r *http.Request) {
	input := strings.ToLower(r.URL.Query()["location"][0])
	var concernedArtists []MyArtist
	var artistsIndex []int
	var err error
	tmpl, err := template.ParseFiles("./templates/datelocdetails.html")
	if err != nil {
		ErrorHandler(500, w, r)
		return
	}
	err = GetArtistData()
	if err != nil {
		ErrorHandler(500, w, r)
		return
	}
	err = GetLocationsData()
	if err != nil {
		ErrorHandler(500, w, r)
		return
	}
	for index, value := range Location.Index {
		for _, loc := range value.Locations {
			if strings.Contains(strings.ToLower(loc), input) {
				artistsIndex = append(artistsIndex, index)
			}
		}
	}
	concernedArtists = getConcernedArtist(artistsIndex, Artist)
	//if no artis has been found for the key word, display not found page
	if len(concernedArtists) == 0 {
		SearchNotFoundHandler(w, r)
		return
	}
	err = tmpl.Execute(w, concernedArtists)
	if err != nil {
		ErrorHandler(500, w, r)
	}
}
// Display all the dates
func DateHandler(w http.ResponseWriter, r *http.Request) {
	err1 := GetDatesData()
	if err1 != nil {
		ErrorHandler(500, w, r)
		return
	}
	tmpl, err := template.ParseFiles("./templates/date.html")
	if err != nil {
		ErrorHandler(500, w, r)
		return
	}
	// data := Formatter(Dates)
	// data = RemoveDuplicateDate(data)
	data := RemoveDuplicateDate(Dates)
	data = Formatter(data)
	err = tmpl.Execute(w, data)
	if err != nil {
		ErrorHandler(500, w, r)
	}
}
func Formatter(data MyDate) MyDate {
	re := regexp.MustCompile(`(\*)`)
	for _, v := range data.Index {
		for i := 0; i < len(v.Dates); i++ {
			v.Dates[i] = re.ReplaceAllString(v.Dates[i], " ")
		}
	}
	return data
}
// Remove the duplicate dates
func RemoveDuplicateDate(data MyDate) MyDate {
	DateMap := make(map[string]bool)
	for i := 0; i < len(data.Index); i++ {
		date := data.Index[i].Dates[:0]
		for _, location := range data.Index[i].Dates {
			if !DateMap[location] {
				date = append(date, location)
				DateMap[location] = true
			}
		}
		data.Index[i].Dates = date
	}
	return data
}
// Display all the locations in location page
func LocationHandler(w http.ResponseWriter, r *http.Request) {
	err1 := GetLocationsData()
	if err1 != nil {
		ErrorHandler(500, w, r)
		return
	}
	tmpl, err := template.ParseFiles("./templates/location.html")
	if err != nil {
		ErrorHandler(500, w, r)
		return
	}
	//data := FormatterLoc(Location)
	//data = RemoveDuplicateLoc(data)
	data := RemoveDuplicateLoc(Location)
	err = tmpl.Execute(w, data)
	if err != nil {
		ErrorHandler(500, w, r)
	}
}
// Remove all duplicated locations
func RemoveDuplicateLoc(data MyLocation) MyLocation {
	locMap := make(map[string]bool)
	for i := 0; i < len(data.Index); i++ {
		locations := data.Index[i].Locations[:0]
		for _, location := range data.Index[i].Locations {
			if !locMap[location] {
				locations = append(locations, location)
				locMap[location] = true
			}
		}
		data.Index[i].Locations = locations
	}
	return data
}
//	func FormatterLoc(data MyLocation) MyLocation {
//		re := regexp.MustCompile(`(\-)|(\_)`)
//		for _, v := range data.Index {
//			for i := 0; i < len(v.Locations); i++ {
//				v.Locations[i] = re.ReplaceAllString(v.Locations[i], " ")
//			}
//		}
//		return data
//	}
// display information on a specific artist
func ArtistHandler(w http.ResponseWriter, r *http.Request) {
	tmpl, err := template.ParseFiles("./templates/artist.html")
	if err != nil {
		ErrorHandler(500, w, r)
		return
	}
	base := path.Base(r.URL.String())
	id, err := strconv.Atoi(base)
	if err != nil {
		ErrorHandler(404, w, r)
		return
	}
	id--
	err1 := GetArtistData()
	if err1 != nil {
		ErrorHandler(500, w, r)
		return
	}
	err2 := GetRelationData()
	if err2 != nil {
		ErrorHandler(500, w, r)
		return
	}
	if id < 0 || id > len(Artist) {
		ErrorHandler(400, w, r)
		return
	}
	artists := ArtistDetails{
		ID:           id,
		Image:        Artist[id].Image,
		Name:         Artist[id].Name,
		Members:      Artist[id].Members,
		FirstAlbum:   Artist[id].FirstAlbum,
		CreationDate: Artist[id].CreationDate,
		Relation:     Relation.Index[id].DatesLocations,
	}
	err = tmpl.Execute(w, artists)
	if err != nil {
		ErrorHandler(500, w, r)
	}
}
// load home page with all artists data
func HomeHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		ErrorHandler(404, w, r)
		return
	}
	tmpl, err := template.ParseFiles("./templates/index.html")
	if err != nil {
		ErrorHandler(500, w, r)
		return
	}
	if r.Method != "GET" {
		ErrorHandler(405, w, r)
		return
	}
	err = GetArtistData()
	if err != nil {
		ErrorHandler(500, w, r)
	}
	err = GetLocationsData()
	if err != nil {
		ErrorHandler(500, w, r)
	}
	data := RemoveDuplicateLoc(Location)
	pageData := PageData{
		Artist:   Artist,
		Location: data,
	}
	err = tmpl.Execute(w, pageData)
	if err != nil {
		ErrorHandler(500, w, r)
		return
	}
}
// Handling all errors
func ErrorHandler(num int, w http.ResponseWriter, r *http.Request) {
	var text, description string
	switch num {
	case 405:
		text = "Bad Method"
		description = "The requested method is not allowed for this resource."
	case 400:
		text = "Bad Request."
		description = "Please check the informations you entered"
	case 404:
		text = "Not Found."
		description = "The page you are looking for cannot be found."
	case 500:
		text = "Internal Server Error."
		description = "Something unexpected happened on the server."
	}
	t, e := template.ParseFiles("./templates/error.html")
	if e != nil {
		http.Error(w, "Internal Server Error", 500)
		return
	}
	w.WriteHeader(num)
	t.Execute(w, err{ErrorNumber: num, ErrorData: text, ErrorDescription: description})
}
