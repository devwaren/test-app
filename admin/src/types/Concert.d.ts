
type Concert = {
    title: string,
    details: string[],
    day: string,
    time: string,
    image: string,
    venue: string,
    video_url: string,
    social_media: string[],
    reference: string[],
    band: string[],
    gallery: string[],
    sm_ticket_url: string[],
    sponsors: string[],

} & Partial<Shared>