/** Debian package names allow only a-z, 0-9 and + - . */
export declare function debianName(name: string): string;
export declare function runPackage(dir: string): Promise<void>;
