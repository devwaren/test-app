import { fetchWeather } from "@/components";
import { useQuery, UseQueryResult } from "@tanstack/react-query";

// Define the props type for the hook
type Props = {
  initialCountry: string;
};

// Add a generic type T for the data fetched
const useFetchWeather = <T,>({
  initialCountry,
}: Props): UseQueryResult<T, Error> => {
  const result = useQuery<T, Error>({
    queryKey: ["weatherData", initialCountry],
    queryFn: () => fetchWeather(initialCountry),
    staleTime: 24 * 60 * 60 * 1000, // Cache data for 24 hours
    retry: 1, // Retry fetching once if it fails
    refetchOnWindowFocus: false, // Disable refetching on window focus
  });

  return result;
};

export { useFetchWeather };
