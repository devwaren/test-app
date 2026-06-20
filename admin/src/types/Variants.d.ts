
type Variants = {
    hidden: {
        opacity: number;
        y: number;
    };
    visible: {
        opacity: number;
        y: number;
        transition: {
            duration: number;
        };
    };
    exit: {
        opacity: number;
        y: number;
        transition: {
            duration: number;
        };
    };
}