import moment from "moment-timezone";
import { useState, useEffect } from "react";

type Props = {};

export default function TimeShower({}: Props) {
  const [currentShow, setCurrentShow] = useState<string>("OFF AIR");
  const [isOffAir, setIsOffAir] = useState<boolean>(true);

  const getShow = () => {
    // Get current time in UTC+08:00
    const now = moment.tz("Asia/Manila");
    const day = now.day();
    const hour = now.hour();
    const minute = now.minute();

    const isTimeInRange = (
      startHour: number = 0,
      startMinute: number = 0,
      endHour: number = 0,
      endMinute: number = 0
    ) => {
      const currentTime = hour * 60 + minute;
      const startTime = startHour * 60 + startMinute;
      const endTime = endHour * 60 + endMinute;

      return currentTime >= startTime && currentTime <= endTime;
    };

    // Show Define Schedule for Each Day

    if (day >= 1 && day <= 4 && isTimeInRange(6, 0, 9, 0)) return "Good Times";
    if (day >= 1 && day <= 4 && isTimeInRange(9, 0, 12, 0))
      return "With DJ Hannah";
    if ((day === 1 || day === 3 || day === 4) && isTimeInRange(16, 0, 18, 0))
      return "With DJ Tin Gamboa";
    if (
      (day === 1 || day === 3 || day === 5) &&
      (isTimeInRange(13, 0, 16, 0) || isTimeInRange(14, 0, 18, 0))
    )
      return "With DJ Tina Ryan";
    if (day >= 1 && day <= 4 && isTimeInRange(18, 0, 20, 0))
      return "Boys Night Out";
    if (day === 5 && isTimeInRange(6, 0, 23, 59)) return "Friday Madness";
    if (day === 5 && isTimeInRange(10, 15, 10, 15)) return "Dear Joe";
    if (day === 6 && isTimeInRange(6, 0, 23, 59)) return "Saturday Slam";
    if (day === 0 && isTimeInRange(6, 0, 23, 59)) return "Sunday Slowdown";

    return "OFF AIR";
  };

  useEffect(() => {
    // Update show information every second
    const interval = setInterval(() => {
      const show = getShow();
      setCurrentShow(show);
      setIsOffAir(show === "OFF AIR");
    }, 1000); // Update every second

    // Cleanup interval on component unmount
    return () => clearInterval(interval);
  }, []);

  return (
    <div className="flex items-center gap-2 bg-yellow-100 dark:bg-slate-600 dark:text-white p-2 rounded-md border text-sm">
      <p>Current Show:</p>
      <p
        className={`font-semibold ${isOffAir ? "dark:text-gray-200" : "text-yellow-800 dark:text-yellow-200"}`}>
        {currentShow}
      </p>
      <i
        className={`bx bxs-album text-[2rem] ${
          isOffAir
            ? "dark:text-gray-200 animate-pulse"
            : "text-green-500 animate-spin"
        } `}></i>
    </div>
  );
}
