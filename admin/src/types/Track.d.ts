type Track = {
    name: string;
    album: {
        images?: { url: string }[];
        id?: string;
        album_type?: string;
        href?: string;
        external_urls?: { spotify: string };
        is_playable?: boolean;
        name?: string;
        release_date?: string;
        total_tracks?: number;
        type?: string;
        uri?: string;
    };
    artists: { name: string }[];
    requestCount?: number;
    external_urls?: { spotify: string };
    is_local?: boolean;
    track_number?: number;
    requestedBy?: string[];
} & Partial<Shared>
