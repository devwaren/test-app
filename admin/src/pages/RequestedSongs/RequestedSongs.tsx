import { Mapper } from "@/components/Fields";
import { useFetchRequestSong } from "@/hooks";
import { Link } from "@tanstack/react-router";

type Props = {};
export default function RequestedSongs({}: Props) {
  const { requestedSongs, isLoading, isError } = useFetchRequestSong();

  if (isLoading) return <div>Loading...</div>;
  if (isError) return <div>Error</div>;

  return (
    <div>
      <h2 className="text-3xl font-impact bg-gradient-to-tr from-yellow-200 to-white bg-clip-text text-transparent">
        Requested Songs
      </h2>
      <p className="my-4">List of Requested Songs from Listeners.</p>

      <div className="grid grid-cols-4 gap-4 max-h-[calc(100vh-15rem)] overflow-y-auto">
        <Mapper array={requestedSongs}>
          {(item: RequestedSong) => (
            <div className="flex items-center justify-between gap-4 p-4 bg-gray-700 border border-gray-500 rounded-md">
              <img src={item.album.images[2].url} alt="" />
              <div className="flex items-center justify-between flex-grow">
                <div>
                  <p>{item.name}</p>
                  <p className="text-sm">
                    Request Count:{" "}
                    {item.requestCount > 0 ? item.requestCount : 1}
                  </p>
                </div>
                <div>
                  <Link
                    to={item.album.external_urls.spotify}
                    className="bg-yellow-300 px-2 py-1 text-black rounded-md">
                    View
                  </Link>
                </div>
              </div>
            </div>
          )}
        </Mapper>
      </div>
    </div>
  );
}
