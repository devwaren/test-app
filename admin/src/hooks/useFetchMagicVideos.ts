import { cyclicRefRemover } from "@/components";
import { useNewQuery } from "./useNewQuery";

const useFetchMagicVideos = (id?: string) => {
  const { data, isLoading, isError } = useNewQuery<{ videos: MagicVideo[] }>({
    key: "magicvideos",
    api: "/api/v1/magic-videos",
    id,
  });

  const magicVideos = cyclicRefRemover(data?.videos) || [];

  return { magicVideos, isLoading, isError };
};

export { useFetchMagicVideos };
