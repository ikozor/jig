// Package slots handles the business time zone and generates bookable time
// slots from opening rules minus existing active bookings, with daylight
// saving time handled (DESIGN §8.5).
//
// Times are stored in UTC and shown in the zone set in jig.yaml.
package slots
