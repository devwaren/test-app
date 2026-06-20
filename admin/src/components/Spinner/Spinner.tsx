import { motion } from "framer-motion";

type Props = {};

export default function Spinner({}: Props) {
  const count = [0, 1, 2, 3, 4];

  return (
    <div className="w-full h-screen flex flex-col justify-center items-center bg-black absolute z-[99] gap-9">
      <div className="relative flex justify-center items-center">
        {/* Spinning Circle with Framer Motion */}
        <motion.div
          className="absolute w-36 h-36 border-8 border-yellow-400 border-t-transparent rounded-full"
          animate={{ rotate: 360 }}
          transition={{ repeat: Infinity, duration: 1.5, ease: "linear" }}
        />

        {/* Logo Image with a scale effect */}
        <motion.img
          src="/favicon.png"
          alt="magic logo"
          className="w-20 h-20"
          initial={{ scale: 0.8, opacity: 0 }}
          animate={{ scale: 1, opacity: 1 }}
          transition={{ duration: 0.5, ease: "easeInOut" }}
        />
      </div>

      {/* Loading text and animated dots */}
      <div className="flex items-center gap-1 mt-5">
        <h1 className="bg-gradient-to-tr from-yellow-400 to-white bg-clip-text text-transparent text-2xl font-bold font-impact mr-3">
          Loading
        </h1>
        <div className="flex gap-1">
          {count.map(index => (
            <motion.div
              key={index}
              className="w-2 h-2 bg-yellow-400 rounded-full"
              animate={{ opacity: [0, 1, 0] }}
              transition={{
                repeat: Infinity,
                duration: 1,
                ease: "easeInOut",
                delay: index * 0.3,
              }}
            />
          ))}
        </div>
      </div>
    </div>
  );
}
