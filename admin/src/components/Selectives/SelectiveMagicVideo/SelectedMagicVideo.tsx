import Spinner from "@/components/Spinner/Spinner";
import { cyclicRefRemover } from "@/components/utils/cyclicremover";
import { useNewQuery } from "@/hooks";
import MoreVideos from "./MoreVideos";

type Props = {
  magicVideoId: string;
};

export default function SelectedMagicVideo({ magicVideoId }: Props) {
  const { data, isLoading, isError } = useNewQuery<{
    video: MagicVideo | MagicVideo[];
  }>({
    key: "magicVideo",
    api: `/api/v1/magic-videos`,
    id: magicVideoId,
  });

  const magicVideos = cyclicRefRemover(data?.video) || null;
  const videoList = Array.isArray(magicVideos)
    ? magicVideos
    : [magicVideos].filter(Boolean);

  if (isLoading) {
    return <Spinner />;
  }

  if (isError) {
    return <div>Something went wrong</div>;
  }

  if (!videoList.length) {
    return <div>No video data available</div>;
  }

  // Assume the first video is the main one
  const {
    title = "Untitled",
    video_url = "",
    show_name = "Unknown Show",
    date = "Unknown Date",
    thumbnail = "",
    socials = [],
  } = videoList[0] || {};

  return (
    <div>
      <h1 className="text-3xl font-impact bg-gradient-to-tr from-yellow-200 to-white bg-clip-text text-transparent">
        Magic Video Selected
      </h1>
      <p>{title}</p>
      <div className="flex gap-4 mt-4">
        <div className="w-full">
          <div className=" h-[40em]">
            <iframe
              src={video_url}
              title={title}
              className="w-full h-full aspect-auto border border-yellow-200/30 rounded-md"
              allow="accelerometer; autoplay; clipboard-write; encrypted-media; gyroscope; picture-in-picture; web-share"></iframe>
          </div>
          <div className="flex gap-2 mt-4  bg-gray-700/60 rounded-md p-2 text-sm items-center">
            <div>
              <p>Thumbnail</p>
              <img src={thumbnail} alt={title} />
            </div>
            <div className="flex flex-col items-center justify-center flex-grow">
              <div>
                <h2>Show Name: {show_name}</h2>
                <p>Date: {date}</p>
                <div className="flex gap-2 flex-col">
                  {socials.map((social, i) => (
                    <a
                      key={i}
                      href={social}
                      target="_blank"
                      rel="noopener noreferrer">
                      {social}
                    </a>
                  ))}
                </div>
              </div>
            </div>
          </div>
          <button className="bg-yellow-300 text-black py-2 px-4 rounded-md mt-4">
            Edit Video
          </button>
        </div>
        <MoreVideos video={magicVideos as MagicVideo} />
      </div>
    </div>
  );
}
