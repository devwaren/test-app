import { AddShows } from "@/components";
import { Mapper } from "@/components/Fields";
import Spinner from "@/components/Spinner/Spinner";
import { useFetchShows, useImageURL } from "@/hooks";
import { useState } from "react";

type Props = {};
export default function Shows({}: Props) {
  const { shows, isLoading, isError } = useFetchShows();
  const [addModal, setAddModal] = useState(false);

  const { imageLink } = useImageURL();

  {
    isLoading && <Spinner />;
  }
  {
    isError && <div>Error</div>;
  }

  const handleToggle = () => setAddModal(prev => !prev);

  return (
    <div>
      {addModal && <AddShows onClose={handleToggle} />}

      <h1 className="text-3xl font-impact bg-gradient-to-tr from-yellow-200 to-white bg-clip-text text-transparent">
        Magic Shows
      </h1>
      <p className="my-4">Latest Shows from Magic</p>
      <button
        className="bg-yellow-300 dark:text-black rounded-md py-1 px-3 mb-4"
        onClick={handleToggle}>
        <span className="bx bx-plus"></span> Add Show
      </button>
      <div>
        <div className="grid grid-cols-2 gap-4 max-h-[calc(100vh-15rem)] overflow-y-auto">
          <Mapper array={shows}>
            {item => (
              <div
                key={item.id}
                className="grid grid-cols-2 place-items-center border border-gray-200 rounded-lg shadow-md h-[23em] overflow-hidden">
                <div className="flex flex-col gap-2 px-4 pb-4 justify-center text-sm h-full py-3">
                  <div className="flex flex-col gap-2">
                    <h2 className="text-4xl font-impact bg-gradient-to-tr from-yellow-300 to-white bg-clip-text text-transparent">
                      {item.show_name}
                    </h2>
                    <p>{item.show_desc}</p>
                  </div>
                  <p>
                    from {item.show_day} at {item.show_time}
                  </p>
                </div>
                <div className="w-2/3 h-full">
                  <img
                    src={imageLink + item.show_image}
                    alt={item.show_name}
                    className="w-full h-full object-contain"
                  />
                </div>
              </div>
            )}
          </Mapper>
        </div>
      </div>
    </div>
  );
}
