/** Snapshot of a book stored in the cart (prices are re-checked by the server at checkout). */
export type CartItem = {
  bookId: string;
  title: string;
  author: string;
  price: number;
  coverColor: string;
  coverUrl?: string;
  format: string;
  quantity: number;
};

export type Coupon = {
  code: string;
  type: "percent" | "fixed";
  /** percent: 10 = 10%; fixed: amount in VND */
  value: number;
  label: string;
};
