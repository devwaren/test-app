
type identicalType = {
    id?: number;
    event_title: string;
    event_desc: string[];
    event_image: string;
    event_day: string;
    event_time: string;
    event_venue: string;
    social_media: string[];
    hosted_by: string;
}

type EventType = {
    events?: identicalType[];
    event?: identicalType;

}