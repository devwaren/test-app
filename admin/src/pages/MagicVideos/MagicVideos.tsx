import { AddMagicVideos } from "@/components";
import Spinner from "@/components/Spinner/Spinner";
import { useFetchMagicVideos, useNavigate } from "@/hooks";
import { useState } from "react";

type Props = {};
export default function MagicVideos({}: Props) {
  const navigate = useNavigate();
  const [showModal, setShowModal] = useState(false);
  const { magicVideos, isLoading, isError } = useFetchMagicVideos();

  if (isLoading) return <Spinner />;
  {
    isLoading && <Spinner />;
  }
  {
    isError && <div>Something went wrong</div>;
  }

  const handleToggle = () => setShowModal(prev => !prev);

  return (
    <div>
      {showModal && <AddMagicVideos onClose={handleToggle} />}
      <h1 className="text-3xl font-impact bg-gradient-to-tr from-yellow-300 to-white bg-clip-text text-transparent">
        Magic Videos
      </h1>
      <p className="my-4">Latest Videos from Magic</p>

      <button
        onClick={handleToggle}
        className="bg-yellow-300 text-black px-4 py-2 rounded-md mb-2">
        Add Magic Video
      </button>

      <div className="grid grid-cols-4 gap-4 max-h-[calc(100vh-15rem)] overflow-y-auto">
        {magicVideos
          .sort(
            (a, b) => new Date(b.date).getTime() - new Date(a.date).getTime()
          )
          .map(video => (
            <div
              key={video.id}
              className="bg-gray-700 rounded-md overflow-hidden"
              onClick={() => navigate(`/dashboard/magic-video/${video.id}`)}>
              <img
                src={video.thumbnail}
                alt={video.title}
                className="w-full h-48 object-cover"
              />
              <div className="p-4">
                <p>{video.title}</p>
                <p className="text-sm my-1">{video.desc}</p>
              </div>
            </div>
          ))}
      </div>
    </div>
  );
}
