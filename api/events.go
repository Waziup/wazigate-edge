package api

import (
	"encoding/json"
	"log"
	"net/http"
	"time"

	"github.com/Waziup/wazigate-edge/edge"
	"github.com/Waziup/wazigate-edge/tools"
	"github.com/globalsign/mgo/bson"
	routing "github.com/julienschmidt/httprouter"
)

// Event represents a Waziup event
type Event struct {
	ID        bson.ObjectId          `json:"id" bson:"_id"`
	Timestamp time.Time              `json:"timestamp" bson:"timestamp"`
	Type      string                 `json:"type" bson:"type"`
	Details   map[string]interface{} `json:"details" bson:"details"`
	DeviceID  string                 `json:"deviceId" bson:"deviceId"`
	Created   time.Time              `json:"created" bson:"created"`
	Meta      Meta                   `json:"meta" bson:"meta"`
}

// GetDeviceEvent implements GET /devices/{deviceID}/events/{eventID}
func GetDeviceEvent(resp http.ResponseWriter, req *http.Request, params routing.Params) {

	getDeviceEvent(resp, params.ByName("device_id"), params.ByName("event_id"))
}

// GetEvent implements GET /events/{eventID}
func GetEvent(resp http.ResponseWriter, req *http.Request, params routing.Params) {

	getDeviceEvent(resp, edge.LocalID(), params.ByName("event_id"))
}

// GetDeviceEvents implements GET /devices/{deviceID}/events
func GetDeviceEvents(resp http.ResponseWriter, req *http.Request, params routing.Params) {

	var query edge.EventsQuery
	if err := query.Parse(req); err != "" {
		http.Error(resp, "bad request: "+err, http.StatusBadRequest)
		return
	}
	getDeviceEvents(resp, params.ByName("device_id"), &query)
}

// GetEvents implements GET /events
func GetEvents(resp http.ResponseWriter, req *http.Request, params routing.Params) {

	var query edge.EventsQuery
	if err := query.Parse(req); err != "" {
		http.Error(resp, "bad request: "+err, http.StatusBadRequest)
		return
	}
	getDeviceEvents(resp, edge.LocalID(), &query)
}

// PostDeviceEvent implements POST /devices/{deviceID}/events
func PostDeviceEvent(resp http.ResponseWriter, req *http.Request, params routing.Params) {

	postDeviceEvent(resp, req, params.ByName("device_id"))
}

// PostEvent implements POST /events
func PostEvent(resp http.ResponseWriter, req *http.Request, params routing.Params) {

	postDeviceEvent(resp, req, edge.LocalID())
}

// DeleteDeviceEvent implements DELETE /devices/{deviceID}/events/{eventID}
func DeleteDeviceEvent(resp http.ResponseWriter, req *http.Request, params routing.Params) {

	deleteDeviceEvent(resp, params.ByName("device_id"), params.ByName("event_id"))
}

// DeleteEvent implements DELETE /events/{eventID}
func DeleteEvent(resp http.ResponseWriter, req *http.Request, params routing.Params) {

	deleteDeviceEvent(resp, edge.LocalID(), params.ByName("event_id"))
}

// PostDeviceEventMeta implements POST /devices/{deviceID}/events/{eventID}/meta
func PostDeviceEventMeta(resp http.ResponseWriter, req *http.Request, params routing.Params) {

	postDeviceEventMeta(resp, req, params.ByName("device_id"), params.ByName("event_id"))
}

// PostEventMeta implements POST /events/{eventID}/meta
func PostEventMeta(resp http.ResponseWriter, req *http.Request, params routing.Params) {

	postDeviceEventMeta(resp, req, edge.LocalID(), params.ByName("event_id"))
}

////////////////////

func getDeviceEvent(resp http.ResponseWriter, deviceID string, eventID string) {

	event, err := edge.GetEvent(deviceID, eventID)
	if err != nil {
		serveError(resp, err)
		return
	}

	resp.Header().Set("Content-Type", "application/json")
	data, _ := json.Marshal(event)
	resp.Write(data)
}

func getDeviceEvents(resp http.ResponseWriter, deviceID string, query *edge.EventsQuery) {

	events, err := edge.FindEvents(deviceID, query)
	if err != nil {
		serveError(resp, err)
		return
	}

	resp.Header().Set("Content-Type", "application/json")
	data, _ := json.Marshal(events)
	if events == nil {
		data = []byte("[]")
	}
	resp.Write(data)
}

func postDeviceEvent(resp http.ResponseWriter, req *http.Request, deviceID string) {

	var event edge.Event
	if err := getReqEvent(req, &event); err != nil {
		http.Error(resp, "bad request: "+err.Error(), http.StatusBadRequest)
		return
	}

	if err := edge.PostEvent(deviceID, &event); err != nil {
		serveError(resp, err)
		return
	}

	log.Printf("[DB   ] Event %s/%s created.\n", deviceID, event.ID.Hex())

	resp.Header().Set("Content-Type", "application/json")
	data, _ := json.Marshal(event.ID)
	resp.Write(data)
}

func postDeviceEventMeta(resp http.ResponseWriter, req *http.Request, deviceID string, eventID string) {

	body, err := tools.ReadAll(req.Body)
	if err != nil {
		http.Error(resp, "bad request: "+err.Error(), http.StatusBadRequest)
		return
	}
	var meta edge.Meta
	err = json.Unmarshal(body, &meta)
	if err != nil {
		http.Error(resp, "bad request: "+err.Error(), http.StatusBadRequest)
		return
	}

	err = edge.SetEventMeta(deviceID, eventID, meta)
	if err != nil {
		serveError(resp, err)
		return
	}

	log.Printf("[DB   ] Event \"%s/%s\" meta changed: %v", deviceID, eventID, meta)
}

func deleteDeviceEvent(resp http.ResponseWriter, deviceID string, eventID string) {

	err := edge.DeleteEvent(deviceID, eventID)
	if err != nil {
		serveError(resp, err)
		return
	}

	log.Printf("[DB   ] Event %s/%s removed.\n", deviceID, eventID)
}

////////////////////

func getReqEvent(req *http.Request, event *edge.Event) error {
	body, err := tools.ReadAll(req.Body)
	if err != nil {
		return err
	}

	err = json.Unmarshal(body, event)
	if err != nil {
		return err
	}

	return nil
}
