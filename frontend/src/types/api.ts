/** Shapes shared by every microservice response. */

export type Paginated<T> = {
  items: T[];
  total: number;
  page: number;
  pageSize: number;
};

export class ApiError extends Error {
  constructor(
    message: string,
    public readonly status: number,
    public readonly path: string,
  ) {
    super(message);
    this.name = "ApiError";
  }
}
