import { useState, useEffect } from "react";
import moment from "moment-timezone";
import { AnimatePresence } from "framer-motion";
import { Load } from "@/components";
import { useFetchWeather } from "@/hooks";

export default function WeatherAPI() {
  const [_currentTimeInManila, setCurrentTimeInManila] = useState("");
  const { data, isLoading, error } = useFetchWeather<Weather>({
    initialCountry: "Philippines",
  });

  // Update the current time in Manila every second
  useEffect(() => {
    const interval = setInterval(() => {
      setCurrentTimeInManila(moment().tz("Asia/Manila").format("h:mm:ss A"));
    }, 1000);

    return () => clearInterval(interval);
  }, []);

  const { name, country } = data?.location || {};
  const { temp_c, feelslike_c, condition } = data?.current || {};
  const { text, icon } = condition || {};

  const weatherIcon = "https:" + icon?.replace(/64x64/g, "128x128");

  if (isLoading) return <p>Loading location and weather data...</p>;
  if (error) return <p>Error: Failed to fetch weather data.</p>;

  return (
    <Load>
      <div className="my-2 z-50 flex items-center border border-black bg-yellow-100/60 dark:bg-gray-400 dark:text-black p-2 lg:px-4 lg:py-2 rounded-md cursor-pointer text-black bg-opacity-60 hover:bg-opacity-80 transition-all overflow-hidden">
        {/* Weather Info Section */}
        <div className="grid grid-cols-3 items-start justify-between flex-grow text-xs lg:text-sm">
          <div className="col-span-2">
            <p>{text}</p>
            <p className="lg:text-4xl">{temp_c}°C</p>
            <p>Feels like: {feelslike_c}°C</p>
          </div>
          <div className="w-[1px] h-full bg-gradient-to-t from-transparent via-black to-transparent mx-4"></div>
        </div>

        {/* Vertical Divider */}

        {/* Weather Icon and Time Section */}
        <div className="flex flex-col items-center justify-between relative">
          {weatherIcon && (
            <div>
              <img
                src={weatherIcon}
                alt="Weather Icon"
                className="w-8 lg:w-24 h-8 lg:h-24 absolute top-[-40px] right-[-40px] opacity-90"
                loading="lazy"
              />
              <div className="relative">
                <p className="text-xs lg:text-sm ml-auto">
                  <span className="bx bxs-map mr-1"></span>
                  {name}, {country}
                </p>
                <p className="text-xs lg:text-sm">
                  Local Time: {_currentTimeInManila}
                </p>
              </div>
            </div>
          )}
        </div>
      </div>

      {/* Weather Widget */}
      <AnimatePresence></AnimatePresence>
    </Load>
  );
}
