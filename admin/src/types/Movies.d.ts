
type Movies = {
    title: string,
    content: string[]
    movie_image: string
    category: string[]
    social_media: string[]
    sponsors: string[]
    cast: string[]
    movie_file: string
    directed_by: string
    rated: string
    rating: number
    advanced_screening_date: string
    screening_time: string
    location_cinema: string
} & Partial<Shared>