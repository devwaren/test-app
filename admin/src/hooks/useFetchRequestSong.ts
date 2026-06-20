import { cyclicRefRemover } from "@/components";
import { useNewQuery } from "./useNewQuery";


const sortByRequest = (music: RequestedSong[]) => {
    return [...music].sort((a, b) => b.requestCount - a.requestCount);
};

const useFetchRequestSong = () => {
    const { data, isLoading, isError } = useNewQuery<{ songs: RequestedSong[] }>({
        key: "requested-songs",
        api: "/api/v1/requestsongs",
        retry: 0,
        interval: 0,
    });

    const cleanedRequestedSongs = cyclicRefRemover(data?.songs) || [];
    const requestedSongs = sortByRequest(cleanedRequestedSongs);

    return { requestedSongs, isLoading, isError };
}

export { useFetchRequestSong };