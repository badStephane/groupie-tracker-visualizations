package handlers

import (
	"net/http"
	"strconv"
	"strings"
	"text/template"
)

//Seach and display a artist by many key words or location
func SearchHandler(w http.ResponseWriter, r *http.Request) {
	tmpl, err := template.ParseFiles("./templates/datelocdetails.html")
	if err != nil {
		ErrorHandler(500, w, r)
		return
	}

	input := strings.ToLower(r.FormValue("bar"))

	pageToHandle := ""
	var (
		isArtist         bool
		artistsIndex     []int
		concernedArtists []MyArtist
	)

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
	//geting th id of artist concerned by the search
	for id, content := range Artist {
		for _, member := range content.Members {

			if strings.Contains(strings.ToLower(content.Name), input) || strings.Contains(strings.ToLower(member), input) || strings.Contains(strings.ToLower(content.FirstAlbum), input) || strconv.Itoa(content.CreationDate) == input {
				artistsIndex = append(artistsIndex, id)
				pageToHandle = "artist"
				isArtist = true
				break
			}
		}
	}
	//if it is not an artist that has been the object of search, redirect to location handler to check this
	if !isArtist {
		url := "http://localhost:8080/location/locationdetails/?location=" + input
		http.Redirect(w, r, url, http.StatusFound)
		return
	}

	if pageToHandle == "artist" {
		concernedArtists = getConcernedArtist(artistsIndex, Artist)
		// fmt.Println(concernedArtists)

		if len(concernedArtists) == 0 {
			SearchNotFoundHandler(w, r)
			return
		}
		err = tmpl.Execute(w, concernedArtists)
		if err != nil {
			ErrorHandler(500, w, r)
		}

	} else {
		SearchNotFoundHandler(w, r)
		return
	}

}

// Handling the page "the keyword is not found"
func SearchNotFoundHandler(w http.ResponseWriter, r *http.Request) {
	tmpl, err := template.ParseFiles("./templates/searchnotfound.html")
	if err != nil {
		ErrorHandler(404, w, r)
	}

	err = tmpl.Execute(w, nil)
	if err != nil {
		ErrorHandler(500, w, r)
	}

}
