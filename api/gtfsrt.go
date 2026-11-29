package api

import (
	"fmt"

	"github.com/MobilityData/gtfs-realtime-bindings/golang/gtfs"
	"google.golang.org/protobuf/proto"
)

// URLTempsReelSNCF : TripUpdates GTFS-RT des trains SNCF (TER compris), environ l'heure qui vient.
//
// La RTM (métro M1) et lecar (ligne 50) ne publient leur temps réel qu'au format SIRI
// (un service SOAP), pas en GTFS-RT : ces lignes affichent donc l'horaire prévu.
const URLTempsReelSNCF = "https://proxy.transport.data.gouv.fr/resource/sncf-gtfs-rt-trip-updates"

// TripUpdates télécharge et décode un flux GTFS-RT (format binaire protobuf).
func TripUpdates(url string) (*gtfs.FeedMessage, error) {
	donnees, err := getBytes(url, 20<<20) // 20 Mo maximum : le flux SNCF fait quelques centaines de Ko
	if err != nil {
		return nil, err
	}
	var flux gtfs.FeedMessage
	if err := proto.Unmarshal(donnees, &flux); err != nil {
		return nil, fmt.Errorf("flux GTFS-RT illisible : %w", err)
	}
	return &flux, nil
}
