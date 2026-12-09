package edge

import (
	"net/http"
	"strconv"
	"time"

	"github.com/globalsign/mgo"
	"github.com/globalsign/mgo/bson"
)

// Event represents a Waziup event.
//
// Events are stored in their own collection (`events`), one document per event,
// both in a device context and in a gateway context:
//
//	{
//	  "timestamp": "2026-12-03T11:45:00",
//	  "type": "service_state",
//	  "details": { "unit": "wazigate.service", "active_state": "active", ... }
//	}
type Event struct {
	ID        bson.ObjectId          `json:"id" bson:"_id"`
	Timestamp time.Time              `json:"timestamp" bson:"timestamp"`
	Type      string                 `json:"type" bson:"type"`
	Details   map[string]interface{} `json:"details" bson:"details"`

	DeviceID string `json:"deviceId" bson:"deviceId"`

	// Metadata, not part of the event payload.
	Created time.Time `json:"created" bson:"created"`
	Meta    Meta      `json:"meta" bson:"meta"`
}

// GetEvent returns the Waziup event with that id.
func GetEvent(deviceID string, eventID string) (*Event, error) {

	var event Event
	err := dbEvents.Find(bson.M{
		"deviceId": deviceID,
		"_id":      bson.ObjectIdHex(eventID),
	}).One(&event)

	if err != nil {
		if err == mgo.ErrNotFound {
			return nil, ErrNotFound
		}
		return nil, CodeError{500, "database error: " + err.Error()}
	}

	return &event, nil
}

// PostEvent stores a new event for this device.
func PostEvent(deviceID string, event *Event) error {

	if event.Timestamp.IsZero() {
		event.Timestamp = time.Now()
	}

	if event.ID == "" {
		event.ID = newID(event.Timestamp)
	}

	event.DeviceID = deviceID
	event.Created = time.Now()

	if event.Details == nil {
		event.Details = map[string]interface{}{}
	}

	err := dbEvents.Insert(event)
	if err != nil {
		return CodeError{500, "database error: " + err.Error()}
	}

	return nil
}

// SetEventMeta changes this events metadata.
func SetEventMeta(deviceID string, eventID string, meta Meta) error {

	var unset = bson.M{}
	var set = bson.M{}
	for key, value := range meta {
		if value == nil {
			unset["meta."+key] = 1
		} else {
			set["meta."+key] = value
		}
	}

	var update = bson.M{}
	if len(set) != 0 {
		update["$set"] = set
	}
	if len(unset) != 0 {
		update["$unset"] = unset
	}

	err := dbEvents.Update(bson.M{
		"deviceId": deviceID,
		"_id":      bson.ObjectIdHex(eventID),
	}, update)

	if err != nil {
		if err == mgo.ErrNotFound {
			return ErrNotFound
		}
		return CodeError{500, "database error: " + err.Error()}
	}

	return nil
}

// DeleteEvent removes this event from the device.
func DeleteEvent(deviceID string, eventID string) error {

	err := dbEvents.Remove(bson.M{
		"deviceId": deviceID,
		"_id":      bson.ObjectIdHex(eventID),
	})

	if err != nil {
		if err == mgo.ErrNotFound {
			return ErrNotFound
		}
		return CodeError{500, "database error: " + err.Error()}
	}

	return nil
}

////////////////////

// EventsQuery is used to range or limit query results.
type EventsQuery struct {
	Limit int64
	From  time.Time
	To    time.Time
	Type  string
}

// Parse reads the HTTP request query parameters into the EventsQuery.
func (query *EventsQuery) Parse(req *http.Request) string {

	var param string
	var err error

	q := req.URL.Query()

	if param = q.Get("from"); param != "" {
		err = query.From.UnmarshalText([]byte(param))
		if err != nil {
			return "Query ?from=.. is mal formatted."
		}
	}

	if param = q.Get("to"); param != "" {
		err = query.To.UnmarshalText([]byte(param))
		if err != nil {
			return "Query ?to=.. is mal formatted."
		}
	}

	if param = q.Get("limit"); param != "" {
		query.Limit, err = strconv.ParseInt(param, 10, 64)
		if err != nil {
			return "Query ?limit=.. is mal formatted."
		}
	}

	if param = q.Get("type"); param != "" {
		query.Type = param
	}

	return ""
}

// GetEvents returns an iterator over all events of a device.
func GetEvents(deviceID string, query *EventsQuery) *EventsIterator {

	m := bson.M{
		"deviceId": deviceID,
	}

	if query.Type != "" {
		m["type"] = query.Type
	}

	var noTime = time.Time{}
	if query.From != noTime || query.To != noTime {
		rng := bson.M{}
		if query.From != noTime {
			rng["$gte"] = query.From
		}
		if query.To != noTime {
			rng["$lte"] = query.To
		}
		m["timestamp"] = rng
	}

	q := dbEvents.Find(m).Sort("timestamp")
	if query.Limit != 0 {
		q.Limit(int(query.Limit))
	}

	return &EventsIterator{
		dbIter: q.Iter(),
	}
}

// EventsIterator iterates over events. Call .Next() to get the next event.
type EventsIterator struct {
	dbIter *mgo.Iter
}

// Next returns the next event or nil.
func (iter *EventsIterator) Next() (*Event, error) {
	var event Event
	if iter.dbIter.Next(&event) {
		return &event, iter.dbIter.Err()
	}
	return nil, mgo.ErrNotFound
}

// Close closes the iterator.
func (iter *EventsIterator) Close() error {
	return iter.dbIter.Close()
}

// FindEvents returns all events of a device matching the query.
func FindEvents(deviceID string, query *EventsQuery) ([]*Event, error) {

	iter := GetEvents(deviceID, query)
	defer iter.Close()

	var out []*Event
	for {
		event, err := iter.Next()
		if err != nil {
			break
		}
		out = append(out, event)
	}

	return out, nil
}
