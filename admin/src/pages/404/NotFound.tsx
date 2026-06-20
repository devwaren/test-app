import { motion } from "framer-motion";

export default function NotFound404() {
  return (
    <section className="w-full h-full flex items-center justify-center text-white ">
      <motion.div
        initial={{ opacity: 0, y: -50 }}
        animate={{ opacity: 1, y: 0 }}
        transition={{ duration: 0.8, ease: "easeOut" }}>
        <motion.div
          className="flex items-center gap-2 text-[1.6em] font-semibold"
          initial={{ opacity: 0 }}
          animate={{ opacity: 1 }}
          transition={{ duration: 0.6, delay: 0.5 }}>
          <motion.h1
            initial={{ scale: 0 }}
            animate={{ scale: 1 }}
            transition={{ type: "spring", stiffness: 200, damping: 15 }}>
            404
          </motion.h1>
          <motion.p>|</motion.p>
          <motion.p>Page Not Found</motion.p>
        </motion.div>
        <motion.p
          className="text-[1.2em] font-thin text-gray-300"
          initial={{ opacity: 0, y: 10 }}
          animate={{ opacity: 1, y: 0 }}
          transition={{ duration: 0.5, delay: 1 }}>
          The page you are looking for does not exist.
        </motion.p>
        <motion.p
          className="text-[1em] font-thin text-gray-300"
          initial={{ opacity: 0, y: 10 }}
          animate={{ opacity: 1, y: 0 }}
          transition={{ duration: 0.5, delay: 1 }}>
          I currently make this page in progress sincerely Dev Waren.
        </motion.p>
      </motion.div>
    </section>
  );
}
