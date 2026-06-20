import { AddNews } from "@/components";
import { Mapper } from "@/components/Fields";
import Spinner from "@/components/Spinner/Spinner";
import { useFetchNews } from "@/hooks";
import { useState } from "react";

type Props = {};
export default function News({}: Props) {
  const { news, isLoading, isError } = useFetchNews();
  const [showModal, setShowModal] = useState(false);
  const handleToggle = () => setShowModal(prev => !prev);

  if (isLoading) return <Spinner />;
  if (isError) return <div>Error...</div>;

  return (
    <div>
      {showModal && <AddNews onClose={handleToggle} />}
      <h1 className="text-3xl font-impact bg-gradient-to-tr from-yellow-200 to-white bg-clip-text text-transparent">
        Magic News
      </h1>
      <p className="my-4">Latest News from Magic</p>

      <button
        onClick={handleToggle}
        className="bg-yellow-300 dark:text-black rounded-md py-1 px-3 mb-4">
        <span className="bx bx-plus"></span> Add News
      </button>
      <div className="grid grid-cols-4 gap-4 max-h-[calc(100vh-15rem)] overflow-y-auto">
        <Mapper array={news}>
          {(item: News) => (
            <div
              key={item.id}
              className="flex flex-col gap-4 flex-grow justify-between bg-yellow-100 dark:bg-gray-800/90 text-black dark:text-white rounded-md overflow-hidden border border-gray-400">
              <div className="w-full h-[12em] max-h-[12em] overflow-hidden">
                <img
                  src={item.news_image}
                  alt={item.title}
                  className="w-full h-full object-cover"
                />
              </div>
              <div className="flex flex-col gap-2 flex-grow px-4 pb-4">
                <h2 className="text-lg font-bold">{item.title}</h2>
                <p className="text-sm flex-grow">
                  {item.content![0].slice(0, 100)}...
                </p>
                <p className="text-sm">Read more..</p>
                <div>
                  <button className="bg-black text-white dark:text-black dark:bg-yellow-200 py-1 px-3 rounded-[5px]">
                    View
                  </button>
                </div>
              </div>
            </div>
          )}
        </Mapper>
      </div>
    </div>
  );
}
