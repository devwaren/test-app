
type Setting = {
    id: string,
    zeno_url: string,
    enable: {
        show_votes: boolean,
        weather: boolean,
        darkmode: boolean,
        particles: boolean
    },
    vote_limit: number,
    vote_cooldown: number
}