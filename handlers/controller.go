package handlers

import (
	"encoding/json"
	"errors"
	"io/ioutil"
	"net/http"
)

var Artist []MyArtist
var Location MyLocation
var Dates MyDate
var Relation MyRelation

type PageData struct {
	Artist   []MyArtist
	Location MyLocation
}

// geting artist data
func GetArtistData() error {
	resp, err := http.Get(baseUrl + "/artists")
	if err != nil {
		return errors.New("error by get")
	}
	defer resp.Body.Close()

	bytes, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		return errors.New("error by ReadAll")
	}
	json.Unmarshal(bytes, &Artist)
	return nil
}

// geting dates data
func GetDatesData() error {
	resp, err := http.Get(baseUrl + "/dates")
	if err != nil {
		return errors.New("error by get")
	}
	defer resp.Body.Close()

	bytes, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		return errors.New("error by ReadAll")
	}
	json.Unmarshal(bytes, &Dates)
	return nil
}

// geting locations data
func GetLocationsData() error {
	resp, err := http.Get(baseUrl + "/locations")
	if err != nil {
		return errors.New("error by get")
	}
	defer resp.Body.Close()

	bytes, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		return errors.New("error by ReadAll")
	}
	json.Unmarshal(bytes, &Location)
	return nil
}

// geting locations data
func GetRelationData() error {
	resp, err := http.Get(baseUrl + "/relation")
	if err != nil {
		return errors.New("error by get")
	}
	defer resp.Body.Close()

	bytes, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		return errors.New("error by ReadAll")
	}
	json.Unmarshal(bytes, &Relation)
	return nil
}
