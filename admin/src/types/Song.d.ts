// NOTE : Spotify API object structure

type Song = {
    album: {
        album_type: string;
        href: string;
        images: {
            height: number;
            url: string;
            width: number;
        }[]
    },
    artists: {
        id: string,
        name: string,
        href: string,
        uri: string,
        type: string,
        external_urls: {
            spotify: string
        },
    }[],
    available_markets: string[],
    disc_number: number,
    duration_ms: number,
    explicit: boolean,
    external_ids: {
        isrc: string
    },
    external_urls: {
        spotify: string
    },
    href: string,
    id: string,
    is_local: boolean,
    name: string,
    popularity: number,
    preview_url: string,
    previewUrl: string,
    track_number: number,
    type: string,
    uri: string,
}