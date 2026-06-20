
const movie: Options = {
    api: `/api/v1/movies`,
    method: "post",
    key: "formKey",
    notify: {
        onSuccess: "Movie added successfully!",
        onError: "Failed to add movie. Please try again.",
    }
}

const music: Options = {
    api: `/api/v1/spotify-music`,
    method: "post",
    key: "spotifyMusic",
    notify: {
        onSuccess: "Music added successfully!",
        onError: "Failed to add music. Please try again.",
    }
}

const magicVideos: Options = {
    api: `/api/v1/magic-videos`,
    method: "post",
    key: "magic-videos",
    notify: {
        onSuccess: "Magic Video added successfully!",
        onError: "Failed to add magic video. Please try again.",
    }
}

const addShows: Options = {
    api: `/api/v1/shows`,
    method: "post",
    key: "formKey",
    notify: {
        onSuccess: "Show added successfully!",
        onError: "Failed to add show. Please try again.",
    }
}

const addNews: Options = {
    api: `/api/v1/news`,
    method: "post",
    key: "formKey",
    notify: {
        onSuccess: "News added successfully!",
        onError: "Failed to add news. Please try again.",
    }
}

export const options = {
    movie,
    music,
    magicVideos,
    addShows,
    addNews
}


