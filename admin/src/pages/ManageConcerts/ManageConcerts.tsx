import { cyclicRefRemover } from "@/components";
import Spinner from "@/components/Spinner/Spinner";
import { useImageURL, useNavigate, useNewQuery } from "@/hooks";

type Props = {};
export default function ManageConcerts({}: Props) {
  const { data, isLoading, isError } = useNewQuery<{ concerts: Concert[] }>({
    key: "ManageConcerts",
    api: "/api/v1/concerts",
  });

  const cleanedConcertData = cyclicRefRemover(data?.concerts);
  const navigate = useNavigate();
  const { imageLink } = useImageURL();

  {
    isLoading && <Spinner />;
  }
  {
    isError && <div>Something went wrong</div>;
  }

  console.log(cleanedConcertData);

  return (
    <div>
      <h1 className="text-3xl font-impact bg-gradient-to-tr from-yellow-200 to-white bg-clip-text text-transparent">
        Magic Concert Connections
      </h1>
      <p className="my-4">Concert List from Magic</p>

      <div className="grid md:grid-cols-1 lg:grid-cols-3 gap-4 max-h-[calc(100vh-15rem)] overflow-y-auto">
        {cleanedConcertData
          ?.sort((a, b) => Date.parse(b.day) - Date.parse(a.day))
          .map(concert => (
            <div
              key={concert.id}
              className="bg-white text-black rounded-[5px] shadow-md overflow-hidden"
              onClick={() =>
                navigate(
                  `/dashboard/concert/${concert.title.replace(/ /g, "")}`
                )
              }>
              <img
                src={imageLink + concert.image}
                alt={concert.title}
                className="w-full"
              />
            </div>
          ))}
      </div>
    </div>
  );
}
