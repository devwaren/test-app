
type Show = {
    show_name: string;
    show_time: string;
    show_day: string;
    show_desc: string;
    show_image: string;
    social_media: string[];
    is_active: boolean;
} & Partial<Shared>