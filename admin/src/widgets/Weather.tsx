import { useEffect } from "react";

const WeatherWidget = () => {
  useEffect(() => {
    // Dynamically load the external weather script
    const script = document.createElement("script");
    script.src = "https://app3.weatherwidget.org/js/?id=ww_416a07b6696b4";
    script.async = true;
    document.body.appendChild(script);

    return () => {
      // Clean up the script when the component is unmounted
      document.body.removeChild(script);
    };
  }, []);

  return (
    <div>
      <div
        id="ww_416a07b6696b4"
        data-v="1.3"
        data-loc="id"
        data-a='{"t":"ticker","lang":"en","sl_lpl":1,"ids":[],"font":"Arial","sl_ics":"one_a","sl_sot":"celsius","cl_bkg":"image","cl_font":"#FFFFFF","cl_cloud":"#FFFFFF","cl_persp":"#81D4FA","cl_sun":"#FFC107","cl_moon":"#FFC107","cl_thund":"#FF5722"}'>
        More forecasts:{" "}
        <a
          href="https://oneweather.org/london/30_days/"
          id="ww_416a07b6696b4_u"
          target="_blank"
          rel="noopener noreferrer">
          London weather forecast 30 days
        </a>
      </div>
    </div>
  );
};

export default WeatherWidget;
