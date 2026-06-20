
type DJ = {
    first_name: string;
    last_name: string;
    desc: string[];
    dj_profile: string;
    dj_display_name: string;
    other_image?: string;
    day: string;
    time: string;
    social_media: string[];
} & Partial<Shared>