import React, { useEffect } from "react";

// Extend the Window interface to include adsbygoogle
declare global {
  interface Window {
    adsbygoogle?: { push: () => void }[];
  }
}

const AdSenseAd: React.FC = () => {
  useEffect(() => {
    if (typeof window !== "undefined" && window.adsbygoogle) {
      window.adsbygoogle.push({
        push: function (): void {
          throw new Error("Function not implemented.");
        },
      });
    }
  }, []);

  return (
    <ins
      className="adsbygoogle"
      style={{ display: "block" }}
      data-ad-client="ca-pub-xxxxxxxxxx" // Replace with your AdSense publisher ID
      data-ad-slot="1234567890" // Replace with your Ad unit ID
      data-ad-format="auto"
      data-full-width-responsive="true"></ins>
  );
};

export default AdSenseAd;
