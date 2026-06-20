import { useImageURL, useNewMutation } from "@/hooks";
import { useState } from "react";
import Modal from "./Modal.tsx";
import { httpClient } from "@/server/api/axios";
import Cookies from "js-cookie";
import { AxiosError } from "axios";
import {
  handleVideoFileChange,
  handleImageFileChange,
  conditionTitles,
  designCardValues,
  designCards,
  handleArrangeMovies,
} from "../func";

type Props = {
  movie: Movies;
};

export default function VideoContents({ movie }: Props) {
  const [isModalOpen, setIsModalOpen] = useState(false);
  const [modalContent, setModalContent] = useState<{
    title: string;
    field: keyof Movies;
    values?: string[];
    value?: string | number;
  } | null>(null);

  const [videoFile, setVideoFile] = useState<File | null>(null);
  const { imageLink } = useImageURL();

  const mutation = useNewMutation({
    key: "update-movie",
    api: `/api/v1/movies/${movie?.id}`,
    method: "put",
    onSuccess: () => {
      alert("Movie updated successfully!");
      setIsModalOpen(false);
    },
    onError: error => {
      console.error("Update failed:", error);
      alert("Failed to update movie. Please try again.");
    },
  });

  // Open modal dynamically
  const openModal = (
    title: string,
    field: keyof Movies,
    value: string | number | string[]
  ) => {
    const isArrayField = Array.isArray(value);
    setModalContent({
      title,
      field,
      values: isArrayField ? value : undefined,
      value: !isArrayField ? value : undefined,
    });
    setIsModalOpen(true);
  };

  // Handle updates for modal content
  const handleSaveChanges = () => {
    if (modalContent) {
      const { field, values, value } = modalContent;

      const updatedValue = values ?? value;

      mutation.mutate({
        ...movie,
        [field]:
          typeof updatedValue === "string" && field === "rating"
            ? parseFloat(updatedValue)
            : updatedValue,
      });
    }
  };

  const handleAddNewItem = () => {
    setModalContent(prev =>
      prev ? { ...prev, values: [...(prev.values || []), ""] } : prev
    );
  };

  const handleRemoveItem = (index: number) => {
    setModalContent(prev => {
      if (prev?.values) {
        const updatedValues = prev.values.filter((_, i) => i !== index);
        return { ...prev, values: updatedValues };
      }
      return prev;
    });
  };

  const handleUpdateItem = (index: number, value: string) => {
    setModalContent(prev => {
      if (prev?.values) {
        const updatedValues = [...prev.values];
        updatedValues[index] = value;
        return { ...prev, values: updatedValues };
      }
      return prev;
    });
  };

  const handleUploadVideo = async () => {
    if (!videoFile) {
      alert("No video file selected.");
      return;
    }

    try {
      const formData = new FormData();
      formData.append("file", videoFile);

      const response = await httpClient.post(`/api/uploads/video`, formData, {
        headers: {
          Authorization: `Bearer ${Cookies.get("token") || ""}`,
          "Content-Type": "multipart/form-data",
          "magic-ancestral-key": import.meta.env.VITE_MAGIC_ANCESTRAL_KEY,
        },
      });

      mutation.mutate({
        ...movie,
        Movie_file: response.data.file_name,
      });
      alert("Video uploaded successfully!");
    } catch (error) {
      if (error instanceof AxiosError) {
        alert(`Failed to upload video: ${error.response?.data.message}`);
      } else {
        console.error("Upload error:", error);
        alert("An error occurred while uploading the video.");
      }
    }
  };

  // Filter out the unwanted fields (created_at, updated_at, and id)
  const filteredMovie = Object.entries(movie).filter(
    ([key]) =>
      key !== "id" &&
      key !== "created_at" &&
      key !== "updated_at" &&
      key !== "movie_file"
  );

  // arrange filtered movie in a specific order

  const arrangedMovie = handleArrangeMovies(filteredMovie);

  return (
    <div className="text-white px-4 sm:px-6 lg:px-8">
      <h2 className="text-2xl mb-4 text-yellow-300 mt-4">Movie Contents</h2>
      <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-6">
        {/* Dynamic Field Sections */}
        {arrangedMovie.map(([key, value]) => (
          <div
            key={key}
            className={`bg-gray-600/40 rounded-md p-4 flex flex-col ${designCards(key)}`}>
            <div className="flex-grow">
              <p className="font-semibold capitalize mb-3">
                {conditionTitles(key)}
              </p>
              <div className={`text-sm`}>
                {Array.isArray(value) ? (
                  // Rendering array values
                  <div className={`${designCardValues(key)}`}>
                    {value.map((item, index) => (
                      <div key={index}>
                        <p className="text-sm">{item}</p>
                      </div>
                    ))}
                  </div>
                ) : (
                  <div>
                    {key === "movie_image" ? (
                      <img src={imageLink + value.toString()} alt="movie" />
                    ) : (
                      value.toString()
                    )}
                  </div>
                )}
              </div>
            </div>
            <div className="flex justify-end">
              <button
                className="bg-yellow-300 mt-2 px-4 py-2 text-black rounded-md"
                onClick={() =>
                  openModal(`Edit ${key}`, key as keyof Movies, value as string)
                }>
                Edit
              </button>
            </div>
          </div>
        ))}

        <div className="col-span-1 bg-gray-600/40 rounded-md p-4">
          <div className="flex items-center justify-between">
            <div>
              <strong>Upload Video:</strong>
              <input
                type="file"
                name="file"
                accept="video/mp4"
                onChange={e => handleVideoFileChange({ e, setVideoFile })} // Trigger file selection
                className="mt-2 mx-3"
              />
            </div>
            {videoFile && (
              <div>
                <span>{videoFile?.name}</span>{" "}
                {/* Display selected file name */}
                <button
                  className="bg-green-500 px-4 py-1 text-white rounded-md ml-4"
                  onClick={handleUploadVideo} // Trigger video upload
                >
                  Upload Video
                </button>
              </div>
            )}
          </div>
        </div>
        <div className="col-span-1 bg-gray-600/40 rounded-md p-4">
          <div className="flex items-center justify-between">
            <div>
              <strong>Upload Image:</strong>
              <input
                type="file"
                name="file"
                accept="image/*"
                onChange={e => handleImageFileChange({ e, setVideoFile })} // Trigger file selection
                className="mt-2 mx-3"
              />
            </div>
            {videoFile && (
              <div>
                <span>{videoFile?.name}</span>{" "}
                {/* Display selected file name */}
                <button
                  className="bg-green-500 px-4 py-1 text-white rounded-md ml-4"
                  onClick={handleUploadVideo} // Trigger video upload
                >
                  Upload Video
                </button>
              </div>
            )}
          </div>
        </div>

        {/* Modal */}
        {isModalOpen && modalContent && (
          <Modal
            title={modalContent.title}
            onClose={() => setIsModalOpen(false)}>
            <div>
              {modalContent.values && (
                <div>
                  {modalContent.values.map((item, index) => (
                    <div key={index} className="flex gap-2 mb-2">
                      <input
                        className="flex-grow p-2 bg-gray-900 text-white rounded"
                        value={item}
                        onChange={e => handleUpdateItem(index, e.target.value)}
                      />
                      <button
                        className="bg-red-500 px-2 text-white rounded"
                        onClick={() => handleRemoveItem(index)}>
                        Remove
                      </button>
                    </div>
                  ))}
                  <button
                    className="bg-green-500 mt-2 px-4 text-white rounded"
                    onClick={handleAddNewItem}>
                    Add New
                  </button>
                </div>
              )}
              {!modalContent.values && (
                <input
                  className="w-full p-2 bg-gray-900 text-white rounded"
                  value={modalContent.value?.toString() || ""}
                  onChange={e =>
                    setModalContent(
                      prev => prev && { ...prev, value: e.target.value }
                    )
                  }
                />
              )}
              <button
                className="bg-yellow-300 mt-4 px-4 py-2 text-black rounded"
                onClick={handleSaveChanges}>
                Save Changes
              </button>
            </div>
          </Modal>
        )}
      </div>
    </div>
  );
}
