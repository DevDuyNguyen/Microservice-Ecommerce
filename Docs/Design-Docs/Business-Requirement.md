# Purpose and scope

## Purpose

Regarding the purpose, this document defines business requirements for a
single-seller (first-party) online bookstore. It is meant as the
starting point to apply microservice architecture for a simple ecommerce
project covering ordering, payment, inventory and fulfilment. It
describes what the business wants, not how to build it.

## Scope

In-scope features:

- Product catalog management

- Advanced search and discovery (title, author, ISBN, genre, etc.)

- Shopping cart and checkout

- Customer account management

- Order management and fulfillment tracking

- Inventory management (first-party stock)

Future features:

- Thông báo thời gian thực qua GUI thay vì phải thông qua Email

- Customer reviews

- **<u>\[important\]</u>** The current version doesn’t dive deep into
  the Product Manage Lifecycle (e.g. Delist, Relist, Temporarily
  deactivate, etc) of books yet. The next big release of the system
  will.

- **<u>\[important\]</u>** The current version doesn’t dive deep into
  the Inventory Management (e.g. stock replenishment, etc) yet. The next
  big release of the system will dedicate an entire module for Inventory
  Management with more sophisticated, complex and industry-standard
  management operations.

- Order management: The current version doesn’t dive deep into this
  business process yet. The next big release of the system will.

- **<u>\[important\]</u>** The current version doesn’t dive deep into
  the Order Delivery Management yet. The next big release of the system
  will.

- Allow user to change the account’s email address in a safe and valid
  way

- Allow user to change the account’s phone number in a safe and valid
  way

- The system must allow customers to filter their purchasing history by
  a specified date range.

- The system must allow customers to search their purchasing history
  using an order number.

- The system provides bookstore employee management capabilities. At
  current version, this system doesn’t dive deep into the real, actual
  business processes of employee management. If possible, in the future,
  a dedicated module for employee management will be researched and
  implemented.

- The bookstore must provide a process for transferring administrative
  responsibilities when an administrator leaves or changes roles.

- Security concerns:

  - pre-account hijacking

- 

> Out-of-scope features:

- Third-party marketplace / multi-vendor functionality

- Advanced AI recommendation engines

- International multi-currency / multi-language

- No advanced, automatic, and complex warehouse management system

# Actors

## Internal Actors

<table>
<caption><p>Table 2.1.1 Internal Actors</p></caption>
<colgroup>
<col style="width: 33%" />
<col style="width: 33%" />
<col style="width: 33%" />
</colgroup>
<thead>
<tr>
<th style="text-align: center;"><strong>Actor ID</strong></th>
<th style="text-align: center;"><strong>Actor Name</strong></th>
<th style="text-align: center;"><strong>Description</strong></th>
</tr>
</thead>
<tbody>
<tr>
<th>IA-01</th>
<td>Inventory Manager</td>
<td>A bookstore inventory manager runs restock reports and places orders
with publishers to replenish sold stock; avoiding overstock; approve or
reject reported cycle count.</td>
</tr>
<tr>
<th>IA-02</th>
<td>Warehouse staff</td>
<td><p>Warehouse staff reconciles receiving totals to invoices and
contacts suppliers about shortages or damages.</p>
<p>Warehouse staff execute physical receipt, putaway, and cycle
counts.</p></td>
</tr>
<tr>
<th>IA-03</th>
<td>Fulfillment staff</td>
<td>Staff who picks, packs and customer’s confirmed orders.</td>
</tr>
<tr>
<th>IA-04</th>
<td>Carrier</td>
<td>Staff who deliver the packaged orders to the customer’s desginated
addresses.</td>
</tr>
<tr>
<th>IA-05</th>
<td>System Administrator</td>
<td>Administrating the system (e.g. configuring the system before
deployment, create employee accounts, etc)</td>
</tr>
<tr>
<th></th>
<td></td>
<td></td>
</tr>
</tbody>
</table>

## External Actors

<table>
<caption><p>Table 2.2.1 External Actors</p></caption>
<colgroup>
<col style="width: 33%" />
<col style="width: 33%" />
<col style="width: 33%" />
</colgroup>
<thead>
<tr>
<th style="text-align: center;"><strong>Actor ID</strong></th>
<th style="text-align: center;"><strong>Actor Name</strong></th>
<th style="text-align: center;"><strong>Description</strong></th>
</tr>
</thead>
<tbody>
<tr>
<th>EA-01</th>
<td>Guest customer</td>
<td>A shopper who can browser the products, but can not purchase them
until registered.</td>
</tr>
<tr>
<th>EA-02</th>
<td>Registered customer</td>
<td>A shopper who has created an account on the platform.</td>
</tr>
<tr>
<th>EA-03</th>
<td>Payment Provider</td>
<td>The payment provider is the external party that moves money and
reports the outcome back to the store. The store never touches the card
network or bank directly.</td>
</tr>
<tr>
<th><p>EA-04</p>
<p><strong>[not done: current system does not support]</strong></p></th>
<td>Supplier</td>
<td>Supplies books and stock availability.</td>
</tr>
<tr>
<th>EA-05</th>
<td>Email System</td>
<td>This system allows the bookstore to send notifications to registered
customers.</td>
</tr>
<tr>
<th>EA-06</th>
<td>Mapbox</td>
<td>This system provides geographical features.</td>
</tr>
</tbody>
</table>

# Business Process

## Order fulfillment

## Cycle Counting

## Inventory Replenishment \[not done: mock only\]

# Business Requirement (what the business must do, have to achieve the business goals)

## Catalogue Management

<table>
<colgroup>
<col style="width: 16%" />
<col style="width: 54%" />
<col style="width: 28%" />
</colgroup>
<thead>
<tr>
<th style="text-align: center;">ID</th>
<th style="text-align: center;">Requirement</th>
<th style="text-align: center;">Purpose</th>
</tr>
</thead>
<tbody>
<tr>
<th><p>BR-CAT-01</p>
<p>[done]</p></th>
<td>The bookstore must maintain a catalogue of books that it sells.</td>
<td>Obvious</td>
</tr>
<tr>
<th><p>BR-CAT-02</p>
<p>[done]</p></th>
<td>The bookstore must maintain accurate product information.</td>
<td>Obvious</td>
</tr>
<tr>
<th><p>BR-CAT-03</p>
<p>[done]</p></th>
<td>The bookstore must organize products into meaningful categories and
subcategories (e.g. Books → Fiction → Fantasy → Epic Fantasy).</td>
<td>Help customers navigate a large catalogue. Example: Fiction →
Fantasy → Epic Fantasy.</td>
</tr>
<tr>
<th><p><del>BR-CAT-04</del></p>
<p>Reason: Current version only support in-print version.</p></th>
<td>The bookstore must distinguish between different editions and
formats of the same book. It must also maintain distinct informations of
different editions, format (e.g. prices, etc)</td>
<td><p>Avoid ambiguity when customers select a product. Example:</p>
<ul>
<li><p>Hardcover, paperback, audiobook and eBook editions of the same
title</p></li>
<li><p>A hardcover and paperback edition may have different
prices.</p></li>
<li><p>etc</p></li>
</ul></td>
</tr>
<tr>
<th><p><del>BR-CAT-05</del></p>
<p><del>[done]</del></p></th>
<td><del>The bookstore must maintain product availability
information.</del></td>
<td><del>Prevent customers from making purchasing decisions based on
misleading availability information. Example: Distinguish in-stock,
out-of-stock, and discontinued titles.</del></td>
</tr>
<tr>
<th></th>
<td></td>
<td></td>
</tr>
<tr>
<th></th>
<td></td>
<td></td>
</tr>
<tr>
<th></th>
<td></td>
<td></td>
</tr>
</tbody>
</table>

## Product Discovery

<table>
<colgroup>
<col style="width: 16%" />
<col style="width: 54%" />
<col style="width: 28%" />
</colgroup>
<thead>
<tr>
<th style="text-align: center;">ID</th>
<th style="text-align: center;">Requirement</th>
<th style="text-align: center;">Purpose</th>
</tr>
</thead>
<tbody>
<tr>
<th style="text-align: center;"><p>BR-DIS-01</p>
<p>[done]</p></th>
<td>The bookstore must allow customers to discover books using relevant
product information.</td>
<td>Support customers who know the title, author or ISBN of a book.</td>
</tr>
<tr>
<th style="text-align: center;"><p>BR-DIS-02</p>
<p>[done]</p></th>
<td>The bookstore must support browsing by product category.</td>
<td>Support customers who have a general interest but have not selected
a particular book.</td>
</tr>
<tr>
<th style="text-align: center;"><p>BR-DIS-03</p>
<p>[done]</p></th>
<td>The bookstore must provide product descriptions and relevant
bibliographic information.</td>
<td>Help customers understand what a book contains before purchasing
it.</td>
</tr>
<tr>
<th style="text-align: center;"><p><del>BR-DIS-04</del></p>
<p>Reason: current version doesn’t support customer reviewing yet.
Future version will.</p></th>
<td>The bookstore must provide mechanisms for customers to evaluate
books before purchasing.</td>
<td>Reduce uncertainty about product suitability. Example: Customer
reviews, ratings and book excerpts.</td>
</tr>
<tr>
<th style="text-align: center;"></th>
<td></td>
<td></td>
</tr>
<tr>
<th style="text-align: center;"></th>
<td></td>
<td></td>
</tr>
<tr>
<th style="text-align: center;"></th>
<td></td>
<td></td>
</tr>
<tr>
<th style="text-align: center;"></th>
<td></td>
<td></td>
</tr>
</tbody>
</table>

## Account Management

<table>
<colgroup>
<col style="width: 16%" />
<col style="width: 54%" />
<col style="width: 28%" />
</colgroup>
<thead>
<tr>
<th style="text-align: center;">ID</th>
<th style="text-align: center;">Requirement</th>
<th style="text-align: center;">Purpose</th>
</tr>
</thead>
<tbody>
<tr>
<th style="text-align: center;"><p>BR-ACC-01</p>
<p>[done]</p></th>
<td>The bookstore must allow customers to establish and updating
customer accounts.</td>
<td>Obvious</td>
</tr>
<tr>
<th style="text-align: center;"><p>BR-ACC-02</p>
<p>[done]</p></th>
<td>The bookstore must support customer to enter correct address
conveniently.</td>
<td>Accurate delivery address is vital for order shipping.</td>
</tr>
<tr>
<th style="text-align: center;"><p>BR-ACC-03</p>
<p>[done]</p></th>
<td>The bookstore must provide customers with access to their purchasing
history.</td>
<td>Help customers review previous purchases and transactions.</td>
</tr>
<tr>
<th style="text-align: center;"><p>BR-ACC-04</p>
<p>[done]</p></th>
<td>The bookstore must provide customers with mechanisms to recover
access to their accounts.</td>
<td>Obvious</td>
</tr>
<tr>
<th style="text-align: center;"><p>BR-ACC-05</p>
<p>[done]</p></th>
<td>The bookstore must establish an initial privileged administrator
account during system deployment.</td>
<td>This authorized personel is required to create accounts for
employees.</td>
</tr>
<tr>
<th style="text-align: center;"><p><del>BR-ACC-06</del></p>
<p>Reason: current version doesn’t dive this deep in to enterprise
employee replacement policy</p></th>
<td>The bookstore must provide a process for transferring administrative
responsibilities when an administrator leaves or changes roles.</td>
<td></td>
</tr>
<tr>
<th style="text-align: center;"><p>BR-ACC-07</p>
<p>[done]</p></th>
<td>The bookstore must provide an authorized process for creating
employee accounts via the authorized personel (privileged
administrator).</td>
<td>Bookstore employees can not create account by themselves. This must
be done via an authorized personnel (e.g. IT administrator)</td>
</tr>
<tr>
<th style="text-align: center;"></th>
<td></td>
<td></td>
</tr>
</tbody>
</table>

## Shopping cart management

<table>
<colgroup>
<col style="width: 18%" />
<col style="width: 53%" />
<col style="width: 28%" />
</colgroup>
<thead>
<tr>
<th style="text-align: center;">ID</th>
<th style="text-align: center;">Requirement</th>
<th style="text-align: center;">Purpose</th>
</tr>
</thead>
<tbody>
<tr>
<th style="text-align: center;"><p>BR-CART-01</p>
<p>[done]</p></th>
<td>The bookstore must allow customers to add books to their carts
before purchasing.</td>
<td>Enable customers to prepare an order before completing the
transaction.</td>
</tr>
<tr>
<th style="text-align: center;"><p>BR-CART-02</p>
<p>[done]</p></th>
<td>The bookstore must allow customers to adjust their carts.</td>
<td>Accommodate changes in purchasing decisions. Example: Add, remove or
change the quantity of a book.</td>
</tr>
<tr>
<th style="text-align: center;"><p>BR-CART-04</p>
<p>[done]</p></th>
<td>The bookstore must provide customers review their carts</td>
<td>Obvious</td>
</tr>
<tr>
<th style="text-align: center;"></th>
<td></td>
<td></td>
</tr>
</tbody>
</table>

## Order Checkout

<table>
<colgroup>
<col style="width: 16%" />
<col style="width: 54%" />
<col style="width: 28%" />
</colgroup>
<thead>
<tr>
<th style="text-align: center;">ID</th>
<th style="text-align: center;">Requirement</th>
<th style="text-align: center;">Purpose</th>
</tr>
</thead>
<tbody>
<tr>
<th style="text-align: center;"><p>BR-ORD-01</p>
<p>[done]</p></th>
<td>The bookstore must support customers in checking out purchase
orders.</td>
<td>To convert the customer’s purchasing intentions into real
orders.</td>
</tr>
<tr>
<th style="text-align: center;"><p>BR-ORD-02</p>
<p>[done]</p></th>
<td><p>The bookstore must collect the information necessary to fulfil
customer orders:</p>
<ul>
<li><p>Delivery information</p></li>
<li><p>Payment information</p></li>
</ul></td>
<td>Ensure that the bookstore can deliver the purchased products.
Example: Customer contact and delivery information, etc.</td>
</tr>
<tr>
<th style="text-align: center;"><p>BR-ORD-03</p>
<p>[done]</p></th>
<td>The bookstore must provide customers with an opportunity to review
their order before confirming the purchase.</td>
<td>Reduce incorrect orders and purchasing disputes.</td>
</tr>
<tr>
<th style="text-align: center;"><p>BR-ORD-04</p>
<p>[done]</p></th>
<td>When the customer successfully checkout their cart into an order
(confirm the order finalization), the bookstore must create a stock
reservation for the order to predict the available-to-sell stock for
other customers, the customer is immediately charged for the order.</td>
<td>Calculate how much stock remains available for other customers to
purchase.</td>
</tr>
<tr>
<th style="text-align: center;"><p>BR-ORD-05</p>
<p>[done]</p></th>
<td>When the customer succesfully cancel an order (before the
dispatching of the order), the stock reservations for that order must be
released, the according Avaliable-To-Sell for each book line must be
increased respectively, and the customer must be refunded.</td>
<td>Calculate how much stock remains available for other customers to
purchase.</td>
</tr>
<tr>
<th style="text-align: center;"><p>BR-ORD-06</p>
<p>[done]</p></th>
<td>The bookstore must refuse any order with bookline exceeding the
book’s ATS</td>
<td>Obvious</td>
</tr>
<tr>
<th style="text-align: center;"></th>
<td></td>
<td></td>
</tr>
</tbody>
</table>

## Payment transactions

<table>
<colgroup>
<col style="width: 16%" />
<col style="width: 54%" />
<col style="width: 28%" />
</colgroup>
<thead>
<tr>
<th style="text-align: center;">ID</th>
<th style="text-align: center;">Requirement</th>
<th style="text-align: center;">Purpose</th>
</tr>
</thead>
<tbody>
<tr>
<th style="text-align: center;"><p>BR-PAY-01</p>
<p>[done]</p></th>
<td>Currently, the bookstore only support visa credit and debit card
payment via Stripe.</td>
<td>Obvious</td>
</tr>
<tr>
<th style="text-align: center;"><p>BR-PAY-02</p>
<p>[done]</p></th>
<td>The customers are charged immediately at the cart checkout when
he/her confirm the order.</td>
<td>Avoid charging for items that later become unavailable</td>
</tr>
<tr>
<th style="text-align: center;"><p>BR-PAY-03</p>
<p>[done]</p></th>
<td>The bookstore must maintain financial records associated with
customer orders.</td>
<td>Support reconciliation, accounting and financial reporting.</td>
</tr>
<tr>
<th style="text-align: center;">BR-PAY-04</th>
<td>If a customer is charged but the order is cancelled (the shipping,
packaging of the order fails), then the bookstore must rely on the
order’s financial record to refund the customer, and notify the customer
about the refund, the cancellation and the cancellation’s reason.</td>
<td>Obvious</td>
</tr>
<tr>
<th style="text-align: center;"><p>BR-PAY-05</p>
<p>[done]</p></th>
<td>At cart checkout, if the system can not charge the customer via the
provided payment information, the order must not be finalized.</td>
<td>Obvious</td>
</tr>
<tr>
<th style="text-align: center;"><p>BR-PAY-06</p>
<p>[done]</p></th>
<td><p>If the finalization of the order is postponed due to failed
payment, the customer has 3 days to fix the payment. Exceeding that time
windows will lead the total removal of the order:</p>
<ul>
<li><p>The stock reservation is released</p></li>
<li><p>The books become available for other customers again
(Available-To-Sell is increased accordingly)</p></li>
<li><p>The order is completely wiped out from the database.</p></li>
</ul></td>
<td>Obvious</td>
</tr>
</tbody>
</table>

## Inventory management

<table>
<colgroup>
<col style="width: 16%" />
<col style="width: 54%" />
<col style="width: 28%" />
</colgroup>
<thead>
<tr>
<th style="text-align: center;">ID</th>
<th style="text-align: center;">Requirement</th>
<th style="text-align: center;">Purpose</th>
</tr>
</thead>
<tbody>
<tr>
<th style="text-align: center;"><p>BR-INV-01</p>
<p>[done]</p></th>
<td><p>Each book is tracked with two quantities that are:</p>
<ul>
<li><p>Physical stock: The actual number of physical copies currently in
the warehouse(s). This number only changes when books are received from
suppliers, books are shipped to customers.</p></li>
<li><p>Available-To-Sell (ATS): The number of copies that customers are
still allowed to buy. Formula is “Available-to-Sell = Physical stock –
Reserved stock”. Example: Table 3.7.1.</p></li>
</ul></td>
<td>To track the actual count of stock and anticipate how much of it is
available for customers to include in their carts.</td>
</tr>
<tr>
<th style="text-align: center;"><p>BR-INV-02</p>
<p>[done]</p></th>
<td>The bookstore must reconcile the system stock with actual physical
stock via cycle counting described at Figure 3.7.1.</td>
<td>Reduce discrepancies between system stock and actual stock.</td>
</tr>
<tr>
<th style="text-align: center;"><p>BR-INV-04</p>
<p><strong><u>[not done: only mock]</u></strong></p></th>
<td>The bookstore must support replenishment of inventory.</td>
<td>Maintain product availability.</td>
</tr>
<tr>
<th style="text-align: center;"></th>
<td></td>
<td></td>
</tr>
</tbody>
</table>

| **Situation** | **Physical stock** | **Reserved** | **Available-to-Sell** |
|----|----|----|----|
| Starting point | 10 | 0 | 10 |
| Customer places order for 2 | 10 | 2 | 8 |
| Another customer tries to buy 9 | 10 | 2 | 8 → Not allowed |
| Order is shipped | 8 | 0 | 8 |
| Order is cancelled before ship | 10 | 0 | 10 |

Table 3.7.1 Example of Available-To-Sell (ATS)

<figure>
<img src="docs/media/media/image1.png"
style="width:6.10886in;height:1.47513in" />
<figcaption><p>Figure 3.7.1 Simple cycle couting flow</p></figcaption>
</figure>

At Figure 3.7.1, the counters and the approvers are separated. Counters
record physical item counts in the system. A supervisor then reviews the
variances before any adjustment posts, and a rejected variance sends the
count back to be counted again. When a cycle count task for a specific
ISBN is created, the bookstore must not start packaging for any orders
involve the ISBN. In the case that an order involving the ISBN is
already in the middle of packaging process, then the bookstore must
signal the fulfillment staffs to hold the packaging process.

## Order fulfilment and delivery (mock only)

<table>
<colgroup>
<col style="width: 18%" />
<col style="width: 53%" />
<col style="width: 28%" />
</colgroup>
<thead>
<tr>
<th style="text-align: center;">ID</th>
<th style="text-align: center;">Requirement</th>
<th style="text-align: center;">Purpose</th>
</tr>
</thead>
<tbody>
<tr>
<th style="text-align: center;">BR-FUL-01</th>
<td>The bookstore must package confirmed customer orders. <strong>If the
order is cancelled during the packaging of the order, the system must
refuse the finalizing the order packaging</strong>.</td>
<td>Ensure customers receive the products they purchased.</td>
</tr>
<tr>
<th style="text-align: center;">BR-FUL-02</th>
<td>The bookstore must deliver packaged orders to customer-designated
addresses.</td>
<td>Ensure customers receive the products they purchased.</td>
</tr>
<tr>
<th style="text-align: center;">BR-FUL-03</th>
<td>The bookstore must provide customers with order and shipment status
information.</td>
<td></td>
</tr>
<tr>
<th style="text-align: center;"><p>BR-FUL-04</p>
<p><strong>[not done: current version doesn’t dive this deep in to
delivery management]</strong></p></th>
<td><p><strong>The bookstore must manage orders that cannot be delivered
or collected successfully</strong>:</p>
<ul>
<li><p>Failed packaging: Refund the customer for the order, cancel the
order, free the stock reservation, notify the customer about the failed
packaging.</p></li>
<li><p>Failed delivery: Refund the customer for the order, cancel the
order, free the stock reservation, notify the customer about the failed
delivery.</p></li>
</ul></td>
<td>Provide appropriate resolution when fulfilment fails.</td>
</tr>
<tr>
<th style="text-align: center;">BR-FUL-05</th>
<td>The bookstore must allow the fulfillment staff assign to an order
packaging task to indicate the inability to accomplish the task
(packaging termination).</td>
<td>Sometime an order can not be packaged. For example, an order line is
out of stock.</td>
</tr>
<tr>
<th style="text-align: center;">BR-FUL-06</th>
<td>The bookstore must allow the carrier assign to an order delivery
task to indicate the inability to accomplish the task (delivery
termination).</td>
<td>Sometime an order can not be delivered. For example,
catastrophe.</td>
</tr>
</tbody>
</table>

# Functional (what system must do to deliver the business requirements)

## Catalogue Management

<table>
<colgroup>
<col style="width: 16%" />
<col style="width: 54%" />
<col style="width: 28%" />
</colgroup>
<thead>
<tr>
<th style="text-align: center;">ID</th>
<th style="text-align: center;">Requirement</th>
<th style="text-align: center;">Purpose</th>
</tr>
</thead>
<tbody>
<tr>
<th style="text-align: center;"><p>FR-CAT-01</p>
<p>[done]</p></th>
<td><p>The system must support the manual creation of authors by storing
the inputed information:</p>
<ul>
<li><p>ISNI</p></li>
<li><p>Name</p></li>
<li><p>Author image</p></li>
<li><p>Author biography</p></li>
</ul>
<p>[3.1]</p></td>
<td>To support BR-CAT-01</td>
</tr>
<tr>
<th style="text-align: center;"><p>FR-CAT-02</p>
<p>[done]</p></th>
<td><p>The system must support the bulding of selling book catalogue by
pulling book metatdata from available databases (e.g. Open Library
(Internet Archive)). The information about book’s authors is also
auto-populated as well.</p>
<p>[4]</p></td>
<td>To support BR-CAT-01. Avoid populating the book database manually as
much as possible.</td>
</tr>
<tr>
<th style="text-align: center;"><p>FR-CAT-03</p>
<p>[done]</p></th>
<td><p>The system must support the manual creation of new books by
storing the inputed book’s information:</p>
<ul>
<li><p>Book title</p></li>
<li><p>Authors</p></li>
<li><p>Product details: Publiser, Publication date, Edition, Language,
Page Count, ISBN-13, ISBN-10.</p></li>
<li><p>Category</p></li>
<li><p>Price</p></li>
<li><p>Book overview</p></li>
</ul>
<p>[1.1] [3.2]</p></td>
<td>To support BR-CAT-01. In case that automatical book creation from
external trusted databases is undoable.</td>
</tr>
<tr>
<th style="text-align: center;"><p>FR-CAT-04</p>
<p>[done]</p></th>
<td>The system will let authorized staffs to edit the details and change
the status selling books. If there is not order, cart related to the
book, the authorized staff can delete it.</td>
<td>To support BR-CAT-01, BR-CAT-02.</td>
</tr>
<tr>
<th style="text-align: center;"><p><strong>FR-CAT-05</strong></p>
<p>[done]</p></th>
<td>At the system setup, its book category hierarchy is populated via
the standard provided by Thema [5].</td>
<td>To support BR-CAT-03.</td>
</tr>
<tr>
<th style="text-align: center;"><p>FR-CAT-06</p>
<p>[done]</p>
<p><strong>[Food for thought: Functional requiremen vs system
operation]</strong></p></th>
<td><p>The system must allow authorized bookstore staffs to traverse the
book category hierarchy and see the details of the current book category
[Thema]:</p>
<ul>
<li><p>Code [Thema]</p></li>
<li><p>Heading</p></li>
<li><p>Note</p></li>
<li><p>Headings and codes of Sub-categories</p></li>
<li><p>Parent’s heading code</p></li>
</ul></td>
<td>To support BR-CAT-03.</td>
</tr>
<tr>
<th style="text-align: center;"><p>FR-CAT-07</p>
<p>[done]</p></th>
<td>The system must allow authorized bookstore staff to create
additional book categories, sub-categories under existing categories
(e.g. creates "Fantasy" under "Fiction").</td>
<td>To support BR-CAT-03.</td>
</tr>
<tr>
<th style="text-align: center;"><p>FR-CAT-08</p>
<p>[done]</p></th>
<td>The system must allow authorized bookstore to modify the details
(heading, note) of existing book categories and delete newly created but
unused categories.</td>
<td>To support BR-CAT-03.</td>
</tr>
<tr>
<th style="text-align: center;"><p>FR-CAT-09</p>
<p>[done]</p></th>
<td>The system must allow authorized bookstore staff to change
parent-child relationships between categories.</td>
<td>To support BR-CAT-03.</td>
</tr>
<tr>
<th style="text-align: center;"><del>FR-CAT-10</del></th>
<td><del>The bookstore must maintain product availability information to
the user.</del></td>
<td><del>To support BR-CAT-05.</del></td>
</tr>
<tr>
<th style="text-align: center;"></th>
<td></td>
<td></td>
</tr>
</tbody>
</table>

## Account Management

<table>
<colgroup>
<col style="width: 16%" />
<col style="width: 54%" />
<col style="width: 28%" />
</colgroup>
<thead>
<tr>
<th style="text-align: center;">ID</th>
<th style="text-align: center;">Requirement</th>
<th style="text-align: center;">Purpose</th>
</tr>
</thead>
<tbody>
<tr>
<th style="text-align: center;"><p>FR-ACC-01</p>
<p>[done]</p></th>
<td><p>The system must allow new customers to create accounts via
submitting the following information:</p>
<ul>
<li><p>User name</p></li>
<li><p>Email</p></li>
<li><p>Password</p></li>
<li><p>Physical address</p></li>
<li><p>Phone number</p></li>
</ul></td>
<td>To support BR-ACC-01.</td>
</tr>
<tr>
<th style="text-align: center;"><p>FR-ACC-02</p>
<p>[done]</p></th>
<td>The system must support the customers to input real valid physical
address during account creations and account updates.</td>
<td>To support BR-ACC-01, BR-ACC-02.</td>
</tr>
<tr>
<th style="text-align: center;"><p>FR-ACC-03</p>
<p>[done]</p></th>
<td>The system must check whether the submitted email address for an
account creation is already associated with an existing customer
account.</td>
<td>To support BR-ACC-01.</td>
</tr>
<tr>
<th style="text-align: center;"><p>FR-ACC-04</p>
<p>[done]</p></th>
<td><p>The system must provide a mechanism to check whether the inputted
phone numbers exist and are valid:</p>
<ul>
<li><p>Format validation</p></li>
<li><p><del>SMS OTP verification</del>. Reason: can not find a free SMS
service provider.</p></li>
</ul></td>
<td>To support BR-ACC-01.</td>
</tr>
<tr>
<th style="text-align: center;"><p>FR-ACC-05</p>
<p>[done]</p></th>
<td><p>The system must provide a mechanism to determine whether the
emails entered by the users during account creations are real and
valid.</p>
<p>Ex: Send account activation link, OTP, etc to the inputted
email.</p></td>
<td>To support BR-ACC-01.</td>
</tr>
<tr>
<th style="text-align: center;"><p>FR-ACC-06</p>
<p>[done]</p></th>
<td>The system must allow an authenticated customer to view their
account information.</td>
<td>To support BR-ACC-01.</td>
</tr>
<tr>
<th style="text-align: center;"><p>FR-ACC-07</p>
<p>[done]</p></th>
<td><p>The system must allow an authenticated customer to update their
basic personal information:</p>
<ul>
<li><p>Name</p></li>
<li><p>Physical address</p></li>
</ul></td>
<td>To support BR-ACC-01.</td>
</tr>
<tr>
<th style="text-align: center;"><p>FR-ACC-08</p>
<p>[done]</p></th>
<td>The system must allow an authenticated customer to change their
account password.</td>
<td>To support BR-ACC-01.</td>
</tr>
<tr>
<th style="text-align: center;"><p>FR-ACC-09</p>
<p>[done]</p></th>
<td><p>The system must allow an authenticated customer to access their
purchasing history:</p>
<ul>
<li><p>Display customer’s orders in chronological order (most recent
purchases displayed first).</p></li>
<li><p>In listing mode: Displaying a summary of each order. This
includes the order number, creation date, status, and total
money.</p></li>
</ul></td>
<td>To support BR-ACC-03.</td>
</tr>
<tr>
<th style="text-align: center;"><p>FR-ACC-10</p>
<p>[done]</p></th>
<td><p>The system must allow the authenticated user to see the details
of a specific order:</p>
<ul>
<li><p>Order number</p></li>
<li><p>Creation date</p></li>
<li><p>Status</p></li>
<li><p>Total order money</p></li>
<li><p>Details of each order line: product id, product name, quantity,
unit money, total money.</p></li>
<li><p>Delivery detail: Delivery address, receiver phone number,
receiver name.</p></li>
</ul></td>
<td>To support BR-ACC-03.</td>
</tr>
<tr>
<th style="text-align: center;"><p>FR-ACC-11</p>
<p>[done]</p></th>
<td>The system must provide Email Reset Link Flow as the mechanism for
the customers to reset their forgotten password.</td>
<td>To support BR-ACC-04.</td>
</tr>
<tr>
<th style="text-align: center;"><p>FR-ACC-12</p>
<p>[done]</p></th>
<td>The system must perform rate limitting for password recovery
requests from the same account.</td>
<td>To support BR-ACC-04.</td>
</tr>
<tr>
<th style="text-align: center;"><p>FR-ACC-13</p>
<p>[done]</p></th>
<td>The system must only send recovery instructions only to the email
address of existing and active customer account.</td>
<td>To support BR-ACC-04.</td>
</tr>
<tr>
<th style="text-align: center;"><p>FR-ACC-14</p>
<p>[done]</p></th>
<td>A new reset request must invalidate the earlier token of Email Reset
Link Flow.</td>
<td>To support BR-ACC-04.</td>
</tr>
<tr>
<th style="text-align: center;"><p>FR-ACC-15</p>
<p>[done]</p></th>
<td>The system must provide a mechanism for creating an initial
administrator account during system deployment.</td>
<td>To support BR-ACC-05.</td>
</tr>
<tr>
<th style="text-align: center;"><p>FR-ACC-16</p>
<p>[done]</p></th>
<td>The system must assign the designated administrator role to the
initial administrator account upon its creation. This grants the initial
administrator account the permissions associated with the administrator
role.</td>
<td>To support BR-ACC-05.</td>
</tr>
<tr>
<th style="text-align: center;"><p>FR-ACC-17</p>
<p>[done]</p></th>
<td>The system must require the initial administrator to establish a new
password upon their first authentication, if a temporary password was
assigned during deployment.</td>
<td>To support BR-ACC-05.</td>
</tr>
<tr>
<th style="text-align: center;"><p>FR-ACC-18</p>
<p>[done]</p></th>
<td><p>The bookstore must allow the authorized personel (privileged
administrator) to create new employee accounts by providing employee
details:</p>
<ul>
<li><p>Employee name</p></li>
<li><p>Image</p></li>
<li><p>Role</p></li>
<li><p>Email</p></li>
<li><p>Phone</p></li>
<li><p>Address</p></li>
</ul></td>
<td></td>
</tr>
<tr>
<th style="text-align: center;"></th>
<td></td>
<td></td>
</tr>
</tbody>
</table>

## Product Discovery

<table>
<colgroup>
<col style="width: 16%" />
<col style="width: 54%" />
<col style="width: 28%" />
</colgroup>
<thead>
<tr>
<th style="text-align: center;">ID</th>
<th style="text-align: center;">Requirement</th>
<th style="text-align: center;">Purpose</th>
</tr>
</thead>
<tbody>
<tr>
<th style="text-align: center;"><p>FR-DIS-01</p>
<p>[done]</p></th>
<td>The system must support a default book search by title for customers
and authorized bookstore staffs.</td>
<td>To support BR-DIS-01.</td>
</tr>
<tr>
<th style="text-align: center;"><p>FR-DIS-02</p>
<p>[done]</p></th>
<td><p>The system must provide customers and authorized staffs the
advanced book search via book details:</p>
<ul>
<li><p>Title</p></li>
<li><p>Author</p></li>
<li><p>ISBN</p></li>
<li><p>Publisher</p></li>
<li><p>Publication date</p></li>
</ul>
<p>[3.3]</p></td>
<td>To support BR-DIS-01.</td>
</tr>
<tr>
<th style="text-align: center;"><p>FR-DIS-03</p>
<p>[done]</p></th>
<td><p>The bookstore must support user browsing by product categories.
This is done via enabling the user to traverse the book category
hierarchy.</p>
<p>Example: [1.]2</p></td>
<td>To support BR-DIS-02</td>
</tr>
<tr>
<th style="text-align: center;"><p>FR-DIS-04</p>
<p>[done]</p></th>
<td><p>When users, staffs click on a book, the system must show the
book’s details:</p>
<ul>
<li><p>Book title</p></li>
<li><p>Authors</p></li>
<li><p>Product details: Publiser, Publication date, Edition, Language,
Page Count, ISBN-13, ISBN-10.</p></li>
<li><p>Category</p></li>
<li><p>Price</p></li>
<li><p>Book overview</p></li>
<li><p>Stock: it is Available-To-Sell (ATS) at the backend</p></li>
</ul></td>
<td>To support BR-DIS-03,</td>
</tr>
<tr>
<th style="text-align: center;"></th>
<td></td>
<td></td>
</tr>
</tbody>
</table>

## Shopping cart management

<table>
<colgroup>
<col style="width: 18%" />
<col style="width: 53%" />
<col style="width: 28%" />
</colgroup>
<thead>
<tr>
<th style="text-align: center;">ID</th>
<th style="text-align: center;">Requirement</th>
<th style="text-align: center;">Purpose</th>
</tr>
</thead>
<tbody>
<tr>
<th style="text-align: center;"><p>FR-CART-01</p>
<p>[done]</p></th>
<td><p>At product listing, the system must allow customers to add books
to cart. Each add-to-cart action means 1 unit of the book is added to
cart. If this action is repeated on the same book, the quantity of the
selected book is increased by 1 unit in the cart.</p>
<p>[2.1][3.4]</p></td>
<td>To support BR-CART-01.</td>
</tr>
<tr>
<th style="text-align: center;"><p>FR-CART-02</p>
<p>[done]</p></th>
<td><p>At book detail page, the system must allow customers to add a
specified quantity (default to 1) of the book into their carts. If this
action is repeated on the same book, the quantity of the selected book
is increased by the specified quantity in the cart.</p>
<p>[2.2][3.5]</p></td>
<td>To support BR-CART-01.</td>
</tr>
<tr>
<th style="text-align: center;"><p>FR-CART-03</p>
<p>[done]</p></th>
<td><p>When adding books (at product listing or product detail), the
system must notify the user whether the product is added to the cart or
some errors have happened (e.g. out of stock, etc).</p>
<p>[2.1][3.4] for notification at product listing</p>
<p>[2.2][3.5] for notification at product listing</p></td>
<td>To support BR-CART-01.</td>
</tr>
<tr>
<th style="text-align: center;"><p>FR-CART-04</p>
<p>[done]</p></th>
<td><p>When the system refuses to add a book to customer’s cart, it must
notify the reason for the abortion:</p>
<ul>
<li><p><del>Book is discontinued</del></p></li>
<li><p>Requested quantity exceeds Available-To-Sell stock
(ATS).</p></li>
<li><p>The book exceeds the quantity limit per book.</p></li>
<li><p>The number of distinct books exceeds the cart limit.</p></li>
<li><p>The number of books exceeds the cart limit.</p></li>
<li><p>System encounters an unexpected error.</p></li>
</ul></td>
<td>To support BR-CART-01.</td>
</tr>
<tr>
<th style="text-align: center;"><p>FR-CART-05</p>
<p>[done]</p></th>
<td>The system must limit the quantity per book in a customer’s cart to
a defined maximum (10).</td>
<td>To support BR-CART-01.</td>
</tr>
<tr>
<th style="text-align: center;"><p>FR-CART-06</p>
<p>[done]</p></th>
<td>The system must limit the number of distinct books in a customer’s
cart to a defined maximum (50).</td>
<td>To support BR-CART-01.</td>
</tr>
<tr>
<th style="text-align: center;"><p>FR-CART-07</p>
<p>[done]</p></th>
<td>The system must limit the number of books in a customer’s cart to a
defined maximum (100).</td>
<td>To support BR-CART-01.</td>
</tr>
<tr>
<th style="text-align: center;"><p>FR-CART-08</p>
<p>[cart]</p></th>
<td><p>The system shall revalidate availability, status and price of
added books when the cart is viewed:</p>
<ul>
<li><p>If a price changes after a title is added, the cart shall show
the new price with a notice before checkout.</p></li>
<li><p>If an in-cart book exceeds the Available-To-Sell (ATS), the
system must notify the users having added the book. The unavailable book
line in customer’s cart shall be flagged as out of stock and show the
current ATS.</p></li>
</ul></td>
<td>To support BR-CART-02, BR-CART-03.</td>
</tr>
<tr>
<th style="text-align: center;"><p>FR-CART-09</p>
<p>[done]</p></th>
<td><p>The system must allow customer to watch their carts. Each cart
line shall show:</p>
<ul>
<li><p>Book cover</p></li>
<li><p>Title</p></li>
<li><p>Authors</p></li>
<li><p>Unit price</p></li>
<li><p>Quantity</p></li>
<li><p>Item line total</p></li>
<li><p>Subtotal for the cart</p></li>
<li><p>Total to pay for the cart</p></li>
</ul>
<p>[2.3] [3.4]</p></td>
<td>To support BR-CART-02, BR-CART-04.</td>
</tr>
<tr>
<th style="text-align: center;"><p>FR-CART-10</p>
<p>[done]</p></th>
<td><p>The customers shall be able to change a line’s quantity and
remove a line in their carts.</p>
<p>[2.3] [3.4]</p></td>
<td>To support BR-CART-02.</td>
</tr>
<tr>
<th style="text-align: center;"><p>FR-CART-11</p>
<p>[done]</p></th>
<td>When a customer modifies the item lines (change quantity, remove the
book) in his/her cart, the system must immediately recalculate, display
the updated line-item subtotal, the cart subtotal and total.</td>
<td>To support BR-CART-02.</td>
</tr>
<tr>
<th style="text-align: center;"><p>FR-CART-12</p>
<p>[done]</p></th>
<td>When a customer increases the quantity of an item line in his/her
cart, the system must revalidate available stock. If the requested
quantity exceeds Available-To-Sell (ATS), the system shall prevent the
increase and inform the customer of the current ATS.</td>
<td>To support BR-CART-02.</td>
</tr>
<tr>
<th style="text-align: center;"></th>
<td></td>
<td></td>
</tr>
</tbody>
</table>

## Order Checkout

<table>
<colgroup>
<col style="width: 16%" />
<col style="width: 54%" />
<col style="width: 28%" />
</colgroup>
<thead>
<tr>
<th style="text-align: center;">ID</th>
<th style="text-align: center;">Requirement</th>
<th style="text-align: center;">Purpose</th>
</tr>
</thead>
<tbody>
<tr>
<th style="text-align: center;"><p>FR-ORD-01</p>
<p>[done]</p></th>
<td><p>For logged-in customers, the system must allow them to checkout
their <strong>UNEMPTY</strong> cart and collecting essential information
for order delivery:</p>
<ul>
<li><p>Receiver name (default to customer account name)</p></li>
<li><p>Delivery address (default to customer account address)</p></li>
<li><p>Receiver phone (default to customer account phone)</p></li>
</ul>
<p><strong>After entering the delivery information, an order will be
created with status of “Unpaid”.</strong></p>
<p>[3.5][2.4]</p></td>
<td>To support BR-ORD-01, BR-ORD-02.</td>
</tr>
<tr>
<th style="text-align: center;"><p>FR-ORD-02</p>
<p>[done]</p></th>
<td>If customer want to re-enter the delivery address, the system must
provide a mechanism to aid the customers in entering the valid
address.</td>
<td>To support BR-ORD-02.</td>
</tr>
<tr>
<th style="text-align: center;"><p>FR-ORD-03</p>
<p>[done]</p></th>
<td>For guest customers, the system requires them to sign in or create
an account. Their carts will be temporarily saved in browser cookie.
Afer signing in, the customers can now process as logged-in
customers.</td>
<td>To support BR-ORD-01.</td>
</tr>
<tr>
<th style="text-align: center;"><p>FR-ORD-04</p>
<p>[done]</p></th>
<td><p>In cart checkout, when a customer inputs a valid delivery
address, the system must calculate the delivery fee and update the order
total pay.</p>
<p>[3.5][2.4]</p></td>
<td>To support BR-ORD-01, BR-ORD-03.</td>
</tr>
<tr>
<th style="text-align: center;"><p>FR-ORD-05</p>
<p>[done]</p></th>
<td><p>When checking out an order (clicking the checkout button), if a
book line exceeds the Available-To-Sell (ATS), the system must mark that
book line with the following information:</p>
<ul>
<li><p>Reasons for being unable to purchase the book line</p></li>
<li><p>Current ATS for the book line</p></li>
</ul>
<p>In addition to that, system must refuse to create “Unpaid” order
until the customer fixes the unprocessable cart lines (remove it, reduce
quantity).</p></td>
<td>To support BR-ORD-06.</td>
</tr>
<tr>
<th style="text-align: center;"><p>FR-ORD-06</p>
<p>[done]</p></th>
<td>After entering the required information for delivery, the system
must initiate the order charging process via Stripe. If the payment is
successful, create corresponding stock reservations for each book lines
within the order, decrease the Available-To-Sell (ATS) accordingly,
change the order’s status to “Confirmed”. Else, the system must refuse
the confirmation of the order (no reservations, changing status to
“Confirmed”), notify the customer about the payment failure, and the
<strong>customer has 3 days to pay for the order before it is completely
removed from the system (pay reconcilation)</strong>.</td>
<td>To support BR-ORD-02.</td>
</tr>
<tr>
<th
style="text-align: center;"><p><strong><del>FR-ORD-07</del></strong></p>
<p><strong><del>[done]</del></strong></p></th>
<td><p><strong><del>After entering the payment information, the system
must provide customers with an opportunity to review their orders before
confirming the purchase:</del></strong></p>
<ul>
<li><p><strong><del>The details of each book
line</del></strong></p></li>
<li><p><strong><del>Subtotal pay</del></strong></p></li>
<li><p><strong><del>Delivery fee</del></strong></p></li>
<li><p><strong><del>Total pay</del></strong></p></li>
</ul></td>
<td><strong><del>To support BR-ORD-03.</del></strong></td>
</tr>
<tr>
<th style="text-align: center;"><p>FR-ORD-08</p>
<p>[done]</p></th>
<td>If a book line becomes unavailable when the customer is about to be
charged by Stripe, the system shall not finalize the order (no
reservation, “Confirmed” status), shall list affected lines with updated
Available-To-Sell (ATS), and shall require customer to reconcile his/her
“unpaid” order, and the customer has 3 days to reconcile the order lines
before it is completely removed from the system (order line
reconcilation).</td>
<td>To support BR-ORD-06.</td>
</tr>
<tr>
<th
style="text-align: center;"><p><strong><del>FR-ORD-09</del></strong></p>
<p><strong><del>[done]</del></strong></p></th>
<td><strong><del>When the customer confirms the checkout of their cart
into an order, the bookstore must charge the customer for the
order.</del></strong></td>
<td><strong><del>To support BR-ORD-04.</del></strong></td>
</tr>
<tr>
<th style="text-align: center;"><p>FR-ORD-10</p>
<p>[done]</p></th>
<td>Customer can cancel an order if it isn’t ready for delivery yet. But
the customer must pay for the Stripe payment transaction fee.</td>
<td>To support BR-ORD-05.</td>
</tr>
<tr>
<th style="text-align: center;"><p>FR-ORD-11</p>
<p>[done]</p></th>
<td>When an order is succesfully cancelled (for many reasons), the stock
reservations for that order must be released, the according
Avaliable-To-Sell for each book line must be increased respectively, the
customer must be refunded, customer is notified about the cancellation
and the refund.</td>
<td>To support BR-ORD-05.</td>
</tr>
<tr>
<th style="text-align: center;"><p>FR-ORD-12</p>
<p>[done]</p></th>
<td>The system must allow the customer to perform payment reconcilation
for unpaid order.</td>
<td></td>
</tr>
<tr>
<th style="text-align: center;"><p>FR-ORD-13</p>
<p>[done]</p></th>
<td>The system must allow the customer to perform order line
reconcilation for unpaid order.</td>
<td></td>
</tr>
</tbody>
</table>

## Payment transactions

<table>
<colgroup>
<col style="width: 16%" />
<col style="width: 54%" />
<col style="width: 28%" />
</colgroup>
<thead>
<tr>
<th style="text-align: center;">ID</th>
<th style="text-align: center;">Requirement</th>
<th style="text-align: center;">Purpose</th>
</tr>
</thead>
<tbody>
<tr>
<th>FR-PAY-01</th>
<td>The system must use Stripe to charge the customers via visa credit
and visa debit cards.</td>
<td>To support BR-PAY-01.</td>
</tr>
<tr>
<th>FR-PAY-02</th>
<td>The system must charge the customer immediately when he/she enters
the payment information into Stripe).</td>
<td>To support BR-PAY-02.</td>
</tr>
<tr>
<th>FR-PAY-03</th>
<td>When a customer is charged, the system must create a financial
record for that charge.</td>
<td>To support BR-PAY-03.</td>
</tr>
<tr>
<th>FR-PAY-04</th>
<td><p>The system must process the payment provider's response to
determine whether payment capture succeeded or failed. Then, update the
payment status of the corresponding order based on the payment
provider's response:</p>
<ul>
<li><p>Success payment =&gt; Finalize the order.</p></li>
<li><p>Failed payment =&gt; Hail the finalization of the order.</p></li>
</ul>
<p>Next, notify the customer of the payment outcome.</p></td>
<td>To support BR-PAY-05.</td>
</tr>
<tr>
<th>FR-PAY-05</th>
<td>The system must allow the customer to re-initate the order
confirmation process of their previously-failed-to-pay cart to update
the payment information in order to pay the order.</td>
<td>To support BR-PAY-06.</td>
</tr>
<tr>
<th><strong>FR-PAY-06</strong></th>
<td><p><strong>At scheduled time (e.g. off-peak hours like midnight,
early morning), the system must batch search and completely remove
unconfirmed orders exceeding the payment or order line reconcilation
time limit:</strong></p>
<ul>
<li><p><strong>The stock reservation is released</strong></p></li>
<li><p><strong>The books become available for other customers again
(Available-To-Sell is increased accordingly)</strong></p></li>
<li><p><strong>The orders is completed wiped out from the
database.</strong></p></li>
</ul></td>
<td><strong>To support BR-PAY-06.</strong></td>
</tr>
<tr>
<th>FR-PAY-07</th>
<td><p>If a customer is charged but the order is cancelled, then the
system must rely on the order’s financial record to:</p>
<ul>
<li><p>Refund the customer</p></li>
<li><p>Create the corresponding refund record and associate it to the
original payment record.</p></li>
<li><p>The stock reservations for that order must be released and the
according Avaliable-To-Sell for each book line must be increased
respectively.</p></li>
<li><p>Notify the user about the order cancellation (reason) and
refund.</p></li>
</ul></td>
<td>To support BR-PAY-04.</td>
</tr>
<tr>
<th></th>
<td></td>
<td></td>
</tr>
</tbody>
</table>

## Inventory management

<table>
<colgroup>
<col style="width: 18%" />
<col style="width: 53%" />
<col style="width: 28%" />
</colgroup>
<thead>
<tr>
<th style="text-align: center;">ID</th>
<th style="text-align: center;">Requirement</th>
<th style="text-align: center;">Purpose</th>
</tr>
</thead>
<tbody>
<tr>
<th>FR-INV-01</th>
<td>For each book, the system must track its physical stock, reservation
for orders and available-to-sell (ATS).</td>
<td>To support BR-INV-01.</td>
</tr>
<tr>
<th>FR-INV-02</th>
<td>ATS shall always equal physical stock minus reserved stock. It shall
never be editable independently.</td>
<td>To support BR-INV-01.</td>
</tr>
<tr>
<th><p><del>FR-INV-03</del></p>
<p>Reason: current version only provides mocking stock
replenishment</p></th>
<td><del>Upon receiving books from supplier, the system must increase
physical stock and update ATS accordingly.</del></td>
<td><del>To support BR-INV-01.</del></td>
</tr>
<tr>
<th>FR-INV-04</th>
<td>The system must create stock reservations when an order is accepted
and decreasing ATS without changing physical stock accordingly.</td>
<td>To support BR-INV-01.</td>
</tr>
<tr>
<th>FR-INV-05</th>
<td><p>When a customer wants to checkout a cart with book line’s
requested quantity larger than the book’s ATS, the system must refuse
the order creation and the exceeding-ATS order line must be marked
with:</p>
<ul>
<li><p>Reason of failure</p></li>
<li><p>Current ATS</p></li>
</ul></td>
<td>To support BR-INV-05.</td>
</tr>
<tr>
<th>FR-INV-06</th>
<td>The system shall release reserved stock on order cancellation and
restoring ATS.</td>
<td>To support BR-INV-01.</td>
</tr>
<tr>
<th>FR-INV-07</th>
<td>A user with authorized permission shall create a count task for one
title (ISBN). The system must automatically assign this task uniformally
to a active warehouse staff.</td>
<td>To support BR-INV-02.</td>
</tr>
<tr>
<th>FR-INV-08</th>
<td><p>Upon the creation of a cycle count task for an ISBN, the system
must immediately calculate and record:</p>
<ul>
<li><p>Timestamp at the creation of the cycle count task</p></li>
<li><p>Being-delivered stock: the number of copies of the ISBN that are
in orders which are already being shipped to the customers.</p></li>
<li><p>Physical stock: the number of physical stocks of the ISBN still
belong to the bookstore even when being shipped to the
customer.</p></li>
<li><p>On-shelf stock: the number of copies of the ISBN that are
actually sitting on the bookstore’s warehouse shelves. The formula is
“On-shelf stock= Physical stock – Being-delivered stock”</p></li>
</ul>
<p>This information will be used to create the cycle count report to the
Inventory Manager.</p></td>
<td style="text-align: center;">To support BR-INV-02.</td>
</tr>
<tr>
<th>FR-INV-09</th>
<td><p>While a count task is open for a book ISBN, any
<em><strong><u>open</u></strong></em> orders with order lines for that
book title will be:</p>
<ul>
<li><p><del>If the order’s status is “Confirmed”, increase the number of
cycle-counting stalling by one. The order will not be assigned to the
fulfillment staff until all related count tasks are finished.
<strong>Reason exclusion: assigning to fulfillment staff is perform
immediately after the order is confirmed</strong>.</del></p></li>
<li><p>If the order’s status is “Being packaged”, increase the number of
cycle-counting stalling by one. The fulfillment staff will be notified
that the order is stalled and further interactions (picking, packaging
termination) will be refused.</p></li>
</ul></td>
<td>To support BR-INV-02.</td>
</tr>
<tr>
<th>FR-INV-10</th>
<td>While a count task is open for an ISBN, if an order involving the
ISBN is already in the middle of packaging process, then the bookstore
must signal the fulfillment staffs to postpone the packaging
process.</td>
<td>To support BR-INV-02.</td>
</tr>
<tr>
<th>FR-INV-11</th>
<td>An order containing several titles relating to counting tasks shall
be held until all its titles’ counts close.</td>
<td>To support BR-INV-02.</td>
</tr>
<tr>
<th>FR-INV-12</th>
<td>The assigned counters shall enter the same counted quantity (a whole
number, zero or more). The system shall record who and when. Then close
the cycle count task.</td>
<td>To support BR-INV-02.</td>
</tr>
<tr>
<th>FR-INV-13</th>
<td><p>Upon the closing of cycle count task, the system must compute
variance as counted quantity minus on-shelf stock. The create a report
of this cycle count task to the approver (inventory manager):</p>
<ul>
<li><p>ISBN, book title, cover of the ISBN to be counted</p></li>
<li><p>Timestamp at the creation of the cycle count task</p></li>
<li><p>Being-delivered stock: the number of copies of the ISBN that are
in orders which are already being shipped to the customers.</p></li>
<li><p>Physical stock: the number of physical stocks of the ISBN still
belong to the bookstore even when being shipped to the
customer.</p></li>
<li><p>On-shelf stock: the number of copies of the ISBN that are
actually sitting on the bookstore’s warehouse shelves. The formula is
“On-shelf stock= Physical stock – Being-delivered stock”</p></li>
<li><p>Counted quantity</p></li>
<li><p>Variance</p></li>
<li><p>End time</p></li>
</ul></td>
<td>To support BR-INV-02.</td>
</tr>
<tr>
<th>FR-INV-14</th>
<td><p>Upon receiving the cycle count task report, the approver
shall:</p>
<ul>
<li><p>Approve: the system must update the physical stock, ATS according
to the variance of the cycle count task. The system records the state of
the count task report as approved.</p></li>
<li><p>Reject: Nothing happens. The system records the state of the
count task report as rejected.</p></li>
</ul></td>
<td>To support BR-INV-02.</td>
</tr>
<tr>
<th>FR-INV-15</th>
<td>The system must ensure that only one active count task shall exist
per ISBN.</td>
<td>To support BR-INV-02.</td>
</tr>
<tr>
<th>FR-INV-16</th>
<td>Stock count adjustments from cycle count must change physical stock
which will then change the ATS accordingly.</td>
<td>To support BR-INV-01.</td>
</tr>
<tr>
<th>FR-INV-17</th>
<td><strong>[not done: Mock only]</strong> The system must enable the
Inventory Manager to replenish the stock by increasing the physical
stocks of books. This also updates the ATS.</td>
<td style="text-align: center;">To support BR-INV-04.</td>
</tr>
<tr>
<th></th>
<td></td>
<td style="text-align: center;"></td>
</tr>
<tr>
<th></th>
<td></td>
<td style="text-align: center;"></td>
</tr>
</tbody>
</table>

## Order fulfilment and delivery (mock only)

<table>
<colgroup>
<col style="width: 16%" />
<col style="width: 54%" />
<col style="width: 28%" />
</colgroup>
<thead>
<tr>
<th style="text-align: center;">ID</th>
<th style="text-align: center;">Requirement</th>
<th style="text-align: center;">Purpose</th>
</tr>
</thead>
<tbody>
<tr>
<th>FR-FUL-01</th>
<td>The system must maintain a list of confirmed customer orders that
are awaiting fulfilment and these orders will be automatically displayed
when the fulfillment staffs search for confirmed orders assgined to them
be fulfilled.</td>
<td>To support BR-FUL-01.</td>
</tr>
<tr>
<th>FR-FUL-02</th>
<td>The system must allow fulfillment employees to search for confirmed
orders by task ID, order ID, order creation date, and fulfilment
status.</td>
<td>To support BR-FUL-01.</td>
</tr>
<tr>
<th>FR-FUL-03</th>
<td><p>The system must allow fulfillment employees to view the details
of a confirmed order in order to package the order:</p>
<ul>
<li><p>Order ID</p></li>
<li><p>Status</p></li>
<li><p>Details of each bookline in the order: book title, cover,
authors, ISBN, edition, quantities, pick status</p></li>
</ul></td>
<td>To support BR-FUL-01.</td>
</tr>
<tr>
<th>FR-FUL-04</th>
<td>For each confirmed order, the system must uniformly distribute the
order packaging workload among its fulfillment staffs.</td>
<td>To support BR-FUL-01.</td>
</tr>
<tr>
<th>FR-FUL-05</th>
<td>The system must allow authorized employees to indicate which
booklines of the assigned order is picked.</td>
<td>To support BR-FUL-01.</td>
</tr>
<tr>
<th>FR-FUL-06</th>
<td>The system must allow authorized employees to record that an order
has completed the picking process. Then the system must mark this order
as ready for delivery.</td>
<td>To support BR-FUL-01.</td>
</tr>
<tr>
<th>FR-FUL-07</th>
<td>For each packaged order, the system must uniformly distribute the
order delivery workload among its carriers.</td>
<td>To support BR-FUL-02.</td>
</tr>
<tr>
<th>FR-FUL-08</th>
<td><p>The system must allow the carriers to see the details of packaged
order assigned to him for delivery:</p>
<ul>
<li><p>Order ID</p></li>
<li><p>Status</p></li>
<li><p>Details of each bookline in the order: book title, cover,
authors, ISBN, edition, quantities</p></li>
</ul>
<p>And delivery information:</p>
<ul>
<li><p>Receiver name</p></li>
<li><p>Delivery address</p></li>
<li><p>Receiver phone</p></li>
</ul></td>
<td>To support BR-FUL-02.</td>
</tr>
<tr>
<th>FR-FUL-09</th>
<td>The system must allow the carriers to search for delivery task
assigned to him/her.</td>
<td>To support BR-FUL-02.</td>
</tr>
<tr>
<th>FR-FUL-10</th>
<td>The system must allow the carrier to mark that a packaged order is
delivered to the customer. On shipment confirmation, the system must
decrease physical and release reserved stock by the shipped quantity,
leaving ATS unchanged.</td>
<td>To support BR-FUL-02, BR-INV-01.</td>
</tr>
<tr>
<th>FR-FUL-11</th>
<td>The bookstore must allow customers to view order status and the
order shipment status information.</td>
<td>To support BR-FUL-03.</td>
</tr>
<tr>
<th>FR-FUL-12</th>
<td><p>The system must allow fulfillment staff assigned to an order
packaging task to terminate the packaging task with reason for the
termination. Then the system must:</p>
<ul>
<li><p>Terminate the task</p></li>
<li><p>Record the termination time</p></li>
<li><p>Initiating the cancellation the order</p></li>
</ul></td>
<td>To support BR-FUL-05</td>
</tr>
<tr>
<th>FR-FUL-13</th>
<td><p>The system must allow carrier assigned to an order delivery task
to terminate the delivery task with reason for the termination. Then the
system must:</p>
<ul>
<li><p>Terminate the task</p></li>
<li><p>Record the termination time</p></li>
<li><p>Initiating the cancellation the order</p></li>
</ul></td>
<td>To support BR-FUL-06</td>
</tr>
<tr>
<th></th>
<td></td>
<td></td>
</tr>
</tbody>
</table>

# Non-functional Requirement

# Business Process Modelling

Read document “Business Process Modelling.drawio”.

# Refereces

- \[1\]: Barnes & Noble: <https://www.barnesandnoble.com/>

  - \[1.1\]:
    <https://www.barnesandnoble.com/w/fundamentals-of-data-engineering-joe-reis/1141119693>

  - \[1.2\]: <https://www.barnesandnoble.com/collections/books/romance>

- \[2\]: Waterstones: <https://www.waterstones.com/>

  - \[2.1\]: put the keyword “database” in the search bar and click find

  - \[2.2\]:
    <https://www.waterstones.com/book/sunrise-on-the-reaping/suzanne-collins/9780702349072>

  - \[2.3\]: create account, add books, view basket

  - \[2.4\]: create account, add books, view basket, click “Next:
    Delivery”

- \[3\]: Amazon book

  - \[3.1\]: <https://www.amazon.com/stores/author/B00Q43XKD6/about>

  - \[3.2\]:
    <https://www.amazon.com/Designing-Data-Intensive-Applications-Reliable-Maintainable/dp/1098119061>

  - \[3.3\]: <https://www.amazon.com/advanced-search/books>

  - \[3.4\]: put the keyword “database” in the search bar and click find

  - \[3.5\]: <https://www.amazon.com/gp/aw/d/1633434672>

  - \[3.4\]: create account, add books, view cart

  - \[3.5\]: create account, add books, view cart, click “Proceed to
    checkout”

  - 

- \[4\]:
  <https://inventlikeanowner.com/blog/fixing-errors-in-the-amazon-catalog/>

- \[5\]: <https://ns.editeur.org/thema/en>

- \[6\]:
  <https://cheatsheetseries.owasp.org/cheatsheets/Forgot_Password_Cheat_Sheet.html>

- \[7\]: <https://isni.org/page/search-database/>

  - ISNI stands for International Standard Name Identifier. It's an ISO
    standard identifier for the public identity of a person or
    organisation involved in creating media content, such as an author.

- d
