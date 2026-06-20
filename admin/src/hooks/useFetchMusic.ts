import { cyclicRefRemover } from "@/components";
import { useNewQuery } from "./useNewQuery";

const sortByVotes = (music: MusicType[]) => {
    return [...music].sort((a, b) => b.votes - a.votes);
};

const useFetchMusic = (id?: string) => {
    const { data, isLoading, isError } = useNewQuery<{ music: MusicType[] }>({
        key: "music-votes",
        api: "/api/v1/spotify-music",
        id,
    });

    const cleanedMusic = cyclicRefRemover(data?.music) || [];
    const music = sortByVotes(cleanedMusic);

    return { music, isLoading, isError };
};

export { useFetchMusic };
