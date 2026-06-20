import { cyclicRefRemover } from "@/components";
import { useNewQuery } from "./useNewQuery";

const useFetchMovies = (id?: string) => {
  const { data, isLoading, isError } = useNewQuery<{ movies: Movies[] }>({
    key: "movies",
    api: "/api/v1/movies",
    id,
  });

  const cleanedMovies = cyclicRefRemover(data?.movies) || [];

  return { cleanedMovies, isLoading, isError };
};

export { useFetchMovies };
