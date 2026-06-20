import { useMutation } from "@tanstack/react-query";
import { useHttp } from "@/hooks/useHttp";
import Cookies from "js-cookie";

type RaffleEntry = {
  id?: string;
  event: string;
  name: string;
  email: string;
  phone: string;
  entry_count: number;
  raffle_entry_ticket: string;
};

const usePostRaffleTicket = () => {
  const { httpClient } = useHttp();

  return useMutation<
    any,
    { response?: { data?: { error?: string } } },
    RaffleEntry
  >({
    mutationFn: (data: RaffleEntry): Promise<void> =>
      httpClient
        .post("/api/v1/raffleentries", data, {
          headers: {
            "Content-Type": "application/json",
            Authorization: `Bearer ${Cookies.get("authToken")}`,
          },
        })
        .then(res => res.data),
    onError: error => {
      // Log the error or handle it globally if needed
      console.error(
        "Backend Error:",
        error?.response?.data?.error || "An unknown error occurred"
      );
    },
  });
};

export { usePostRaffleTicket };
