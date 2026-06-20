import { cyclicRefRemover } from "@/components";
import { useNavigate, useNewQuery } from "@/hooks";

type Props = {
  video: MagicVideo;
};
export default function MoreVideos({ video }: Props) {
  const navigate = useNavigate();

  const { data, isLoading, isError } = useNewQuery<{ videos: MagicVideo[] }>({
    key: "more-videos",
    api: "/api/v1/magic-videos",
  });

  if (isLoading) return <div>Loading...</div>;
  if (isError) return <div>Error</div>;

  const cleanedVideos = cyclicRefRemover(data?.videos) || null;

  const filteredVideos = cleanedVideos?.filter(
    v => v.id !== video.id && v.show_name === video.show_name
  );

  return (
    <div className="flex flex-col gap-4 px-4 lg:px-0">
      <p className="text-black dark:text-gray-400">More Videos</p>
      {filteredVideos?.map(({ id, thumbnail, title, provider, desc }) => (
        <div
          key={id}
          className="flex flex-col bg-gray-300 dark:bg-gray-800 rounded-md overflow-hidden"
          onClick={() => navigate(`/dashboard/magic-video/${id}`)}>
          <img src={thumbnail} alt={title} />
          <div className="p-2 text-black dark:text-gray-400">
            <p className="my-2">{title}</p>
            <p>{desc}</p>
            <p>{provider}</p>
          </div>
        </div>
      ))}
    </div>
  );
}
