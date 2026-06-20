type SpotifyAlbum = `spotify:track:${string}`
type SpotifyAlbumApi = `https://api.spotify.com/v1/albums/${string}`

type Album = {
    album_type: string,
    images: {
        url: string
    }[],
    is_playable: boolean,
    release_date: string,
    release_date_precision: string,
    type: string,
    uri: SpotifyAlbum,
    href: SpotifyAlbumApi,
    id: string,
    external_urls: {
        spotify: string
    }
}

type RequestedSong = {
    name: string,
    album: Album,
    artists: {
        name: string
    }[],
    external_urls: {
        spotify: string
    },
    is_local: string,
    track_number: number
    requestedBy: string[],
    requestCount: number
}