export function cyclicRefRemover<T>(obj: T, circularKeys: string[] = []): T {
    const seen = new WeakSet();

    function recursiveRemove(value: any): any {
        if (typeof value !== "object" || value === null) {
            return value; // Primitives remain unchanged
        }

        if (seen.has(value)) {
            return value; // Stop recursion on circular references but keep the reference intact
        }

        seen.add(value);

        if (Array.isArray(value)) {
            return value.map(item => recursiveRemove(item));
        }

        const result: Record<string, any> = {};
        for (const [key, val] of Object.entries(value)) {
            if (circularKeys.includes(key)) {
                result[key] = undefined; // Set circular keys to undefined
            } else {
                result[key] = recursiveRemove(val);
            }
        }

        return result;
    }

    return recursiveRemove(obj) as T;
}
