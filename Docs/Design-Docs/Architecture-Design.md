# Document Objectives

The primary purposes of this document are to:

- Illustrating Microservice Architure as the external architecture of
  ecommerce bookstore system. In addition to that, this doc must also
  show the thought process of producing such Microservice Architecture.
  The thought process is deeply inspired by \[1\] and the architecture
  will be mostly modelled via C4Model as in \[2\].

- Illustrating N-Layred Architecture as the internal architecture of
  each microservice. The architecture will be mostly modelled via
  C4Model as in \[2\].

- Providing a high-level implementation design that the developers can
  follow to realize the ecommerce bookstore system.

# Identifying System Operations \[1\]

## High-level Domain Model

<figure>
<img src="docs/media/media/image1.png"
style="width:6.5in;height:3.98958in" />
<figcaption><p>Figure 2.1.1 High-level Domain Model</p></figcaption>
</figure>

This step of identifying the high-level Domain Model is inspired by
\[1\]. More specifically, the high-level domain model in Figure 2.1.1 is
extracted via applying the noun analysis on the functional requirements
from the document “Ecommerce Bookstore Business Requirement Document”.

## System Operations

In \[1\], a system operation is an abstraction of a request that the
application must handle. In addition to that, the behaviour of a system
operation is described in terms of its effects on the domain objects and
the relationships between domain objects. More specifically, a system
operation can create, destroy, update, query domain objects and the
relationships between these objects.

This step of identifying the system operations is inspired by \[1\].
That is, performing the verb analysis on the functional requirements
from the document “Ecommerce Bookstore Business Requirement Document” to
identify system operations. Then relying on the related functional
requirements and the high-level domain model to compile the
specification for each system operation. A system operation
specification consists of \[1\]:

- Parameters

- Return values

- The behavior of the specification described in terms of its effects on
  the domain objects, relationships of domain objects: Pre-conditions,
  post-conditions.

### Manually creating an author \[assigned\]

<table>
<colgroup>
<col style="width: 50%" />
<col style="width: 50%" />
</colgroup>
<thead>
<tr>
<th>System Operation</th>
<th>Manually creating an author</th>
</tr>
</thead>
<tbody>
<tr>
<th>Related functional requirements</th>
<td>FR-CAT-01</td>
</tr>
<tr>
<th>Parameters</th>
<td>Name, Image, Biography</td>
</tr>
<tr>
<th>Returns</th>
<td>Details of the author</td>
</tr>
<tr>
<th>Preconditions</th>
<td><ul>
<li><p>Author is the inputed ISNI does not exist.</p></li>
</ul></td>
</tr>
<tr>
<th>Post-conditions</th>
<td>An author is created</td>
</tr>
</tbody>
</table>

### Automatic book import \[assigned\]

<table>
<colgroup>
<col style="width: 50%" />
<col style="width: 50%" />
</colgroup>
<thead>
<tr>
<th>System Operation</th>
<th>Automatic book import</th>
</tr>
</thead>
<tbody>
<tr>
<th>Related functional requirements</th>
<td>FR-CAT-02</td>
</tr>
<tr>
<th>Parameters</th>
<td>Book ISBN</td>
</tr>
<tr>
<th>Returns</th>
<td>Details of the book</td>
</tr>
<tr>
<th>Preconditions</th>
<td><ul>
<li><p>Book with the inputed ISBN does not exist</p></li>
</ul></td>
</tr>
<tr>
<th>Post-conditions</th>
<td><ul>
<li><p>The book is created by pulling the details from Open Library
(Internet Archive) with stocks set to 0 and status of
“Selling”.</p></li>
<li><p>If there is an author of the book does not exist yet,
automatically import that author from Open Library (Internet
Archive).</p></li>
<li><p>The newly created book is associated with its authors.</p></li>
</ul></td>
</tr>
</tbody>
</table>

### Manually creating a book \[assigned\]

<table>
<colgroup>
<col style="width: 50%" />
<col style="width: 50%" />
</colgroup>
<thead>
<tr>
<th>System Operation</th>
<th>Manually creating a book</th>
</tr>
</thead>
<tbody>
<tr>
<th>Related functional requirements</th>
<td>FR-CAT-03</td>
</tr>
<tr>
<th>Parameters</th>
<td>Title, ISNIs of Authors, Publiser, Publication date, Edition,
Language, Page Count, ISBN-13, ISBN-10, Category code, Price, Book
overview.</td>
</tr>
<tr>
<th>Returns</th>
<td>Details of the book</td>
</tr>
<tr>
<th>Preconditions</th>
<td><ul>
<li><p>Book with the inputed ISBN does not exist.</p></li>
<li><p>There are existing authors associated with the inputed
ISNIs.</p></li>
<li><p>There is an existing book category.</p></li>
<li><p>Publication date must be lower than the current date.</p></li>
<li><p>Page count, price must be greater than 0.</p></li>
</ul></td>
</tr>
<tr>
<th>Post-conditions</th>
<td><ul>
<li><p>The book is created with stocks set to 0 and status of
“Selling”.</p></li>
<li><p>The newly created book is associated with its authors.</p></li>
</ul></td>
</tr>
</tbody>
</table>

### Modifying book \[assigned\]

<table>
<colgroup>
<col style="width: 50%" />
<col style="width: 50%" />
</colgroup>
<thead>
<tr>
<th>System Operation</th>
<th>Modifying book</th>
</tr>
</thead>
<tbody>
<tr>
<th>Related functional requirements</th>
<td>FR-CAT-04</td>
</tr>
<tr>
<th>Parameters</th>
<td><p>-Book ID</p>
<p>-Update information: Title, ISNIs of Authors, Publiser, Publication
date, Edition, Language, Page Count, ISBN-13, ISBN-10, Category code,
Price, Book overview.</p></td>
</tr>
<tr>
<th>Returns</th>
<td>Details of the book</td>
</tr>
<tr>
<th>Preconditions</th>
<td><ul>
<li><p>There must be an existing book associated with the inputed Book
ID.</p></li>
<li><p>Another book with the inputed ISBN must not exist.</p></li>
<li><p>There are existing authors associated with the inputed
ISNIs.</p></li>
<li><p>There is an existing book category.</p></li>
<li><p>Publication date must be lower than the current date.</p></li>
<li><p>Page count, price must be greater than 0.</p></li>
</ul></td>
</tr>
<tr>
<th>Post-conditions</th>
<td><ul>
<li><p>The book updated with the inputed changes.</p></li>
</ul></td>
</tr>
</tbody>
</table>

### Deleting a book \[assigned\]

<table>
<colgroup>
<col style="width: 50%" />
<col style="width: 50%" />
</colgroup>
<thead>
<tr>
<th>System Operation</th>
<th>Deleting a book</th>
</tr>
</thead>
<tbody>
<tr>
<th>Related functional requirements</th>
<td>FR-CAT-04</td>
</tr>
<tr>
<th>Parameters</th>
<td>Book ISBN</td>
</tr>
<tr>
<th>Returns</th>
<td>Success or failure</td>
</tr>
<tr>
<th>Preconditions</th>
<td><ul>
<li><p>There must be an existing book associated with the inputed
ISBN.</p></li>
<li><p>There is no existing order, cart related to the book.</p></li>
</ul></td>
</tr>
<tr>
<th>Post-conditions</th>
<td><ul>
<li><p>The inputed book is deleted</p></li>
</ul></td>
</tr>
</tbody>
</table>

### Viewing details of a book category \[assigned\]

<table>
<colgroup>
<col style="width: 50%" />
<col style="width: 50%" />
</colgroup>
<thead>
<tr>
<th>System Operation</th>
<th>Viewing details of a book category</th>
</tr>
</thead>
<tbody>
<tr>
<th>Related functional requirements</th>
<td>FR-CAT-06</td>
</tr>
<tr>
<th>Parameters</th>
<td>Category code</td>
</tr>
<tr>
<th>Returns</th>
<td><p>Details of the book category:</p>
<ul>
<li><p>Code (Thema)</p></li>
<li><p>Heading</p></li>
<li><p>Note</p></li>
<li><p>Headings and codes of Sub-categories</p></li>
<li><p>Parent’s heading and code (thema)</p></li>
</ul></td>
</tr>
<tr>
<th>Preconditions</th>
<td><ul>
<li><p>There must be an existing book category associated with the
inputed category code.</p></li>
</ul></td>
</tr>
<tr>
<th>Post-conditions</th>
<td></td>
</tr>
</tbody>
</table>

### Creating an additional book category \[assigned\] 

<table>
<colgroup>
<col style="width: 50%" />
<col style="width: 50%" />
</colgroup>
<thead>
<tr>
<th>System Operation</th>
<th>Creating an additional book category</th>
</tr>
</thead>
<tbody>
<tr>
<th>Related functional requirements</th>
<td>FR-CAT-07</td>
</tr>
<tr>
<th>Parameters</th>
<td><ul>
<li><p>Inventory Manager account ID</p></li>
<li><p>Code (Thema)</p></li>
<li><p>Heading</p></li>
<li><p>Note</p></li>
<li><p>Parent’s code (thema)</p></li>
</ul></td>
</tr>
<tr>
<th>Returns</th>
<td><p>Details of the book category:</p>
<ul>
<li><p>Code (Thema)</p></li>
<li><p>Heading</p></li>
<li><p>Note</p></li>
<li><p>Parent’s heading and code (thema)</p></li>
</ul></td>
</tr>
<tr>
<th>Preconditions</th>
<td><ul>
<li><p>There must be an active inventory manager account associated with
the inventory manager account ID.</p></li>
<li><p>There must be no existing book category associated with the
inputed Code (Thema) and the heading.</p></li>
<li><p>There must be an existing book category associated with the
parent’s Code (Thema).</p></li>
</ul></td>
</tr>
<tr>
<th>Post-conditions</th>
<td><ul>
<li><p>A book category is created and associated with its
parent.</p></li>
</ul></td>
</tr>
</tbody>
</table>

### Modifying a book category \[assigned\]

<table>
<colgroup>
<col style="width: 50%" />
<col style="width: 50%" />
</colgroup>
<thead>
<tr>
<th>System Operation</th>
<th>Modifying a book category</th>
</tr>
</thead>
<tbody>
<tr>
<th>Related functional requirements</th>
<td>FR-CAT-08</td>
</tr>
<tr>
<th>Parameters</th>
<td><ul>
<li><p>Inventory Manager account ID</p></li>
<li><p>Code (Thema)</p></li>
<li><p>Heading</p></li>
<li><p>Note</p></li>
</ul></td>
</tr>
<tr>
<th>Returns</th>
<td><p>Details of the book category:</p>
<ul>
<li><p>Code (Thema)</p></li>
<li><p>Heading</p></li>
<li><p>Note</p></li>
</ul></td>
</tr>
<tr>
<th>Preconditions</th>
<td><ul>
<li><p>There must be an active inventory manager account associated with
the inventory manager account ID.</p></li>
<li><p>There must not be another existing book category associated with
the inputed Code (Thema) and the heading.</p></li>
</ul></td>
</tr>
<tr>
<th>Post-conditions</th>
<td><ul>
<li><p>A book category is updated with the changes.</p></li>
</ul></td>
</tr>
</tbody>
</table>

### Deleting a book category \[assigned\]

<table>
<colgroup>
<col style="width: 50%" />
<col style="width: 50%" />
</colgroup>
<thead>
<tr>
<th>System Operation</th>
<th>Deleting a book category</th>
</tr>
</thead>
<tbody>
<tr>
<th>Related functional requirements</th>
<td>FR-CAT-08</td>
</tr>
<tr>
<th>Parameters</th>
<td><ul>
<li><p>Inventory Manager account ID</p></li>
<li><p>Code (Thema)</p></li>
</ul></td>
</tr>
<tr>
<th>Returns</th>
<td>Success/Fail</td>
</tr>
<tr>
<th>Preconditions</th>
<td><ul>
<li><p>There must be an active inventory manager account associated with
the inventory manager account ID.</p></li>
<li><p>There must be an existing book category associated with the
inputed Code (Thema) and the heading.</p></li>
<li><p>There must be no existing book belong to the category.</p></li>
<li><p>There must be no existing subcategories of the category.</p></li>
</ul></td>
</tr>
<tr>
<th>Post-conditions</th>
<td><ul>
<li><p>A book category is deleted</p></li>
</ul></td>
</tr>
</tbody>
</table>

### Modifying parent-child relationship of a book category \[assigned\]

<table>
<colgroup>
<col style="width: 50%" />
<col style="width: 50%" />
</colgroup>
<thead>
<tr>
<th>System Operation</th>
<th>Modifying parent-child relationship of a book category</th>
</tr>
</thead>
<tbody>
<tr>
<th>Related functional requirements</th>
<td>FR-CAT-0̣9</td>
</tr>
<tr>
<th>Parameters</th>
<td><ul>
<li><p>Inventory Manager account ID</p></li>
<li><p>Child category’s Code (Thema)</p></li>
<li><p>New parent category’s Code (Thema)</p></li>
</ul></td>
</tr>
<tr>
<th>Returns</th>
<td>Success/Fail</td>
</tr>
<tr>
<th>Preconditions</th>
<td><ul>
<li><p>There must be an active inventory manager account associated with
the inventory manager account ID.</p></li>
<li><p>There must be an existing book category associated with the
inputed child’s Code (Thema) and parrent’s Code.</p></li>
</ul></td>
</tr>
<tr>
<th>Post-conditions</th>
<td><ul>
<li><p>The child book category is associated with the new parent
category.</p></li>
</ul></td>
</tr>
</tbody>
</table>

### Customer registration \[assigned\]

<table>
<colgroup>
<col style="width: 50%" />
<col style="width: 50%" />
</colgroup>
<thead>
<tr>
<th>System Operation</th>
<th>Customer registration</th>
</tr>
</thead>
<tbody>
<tr>
<th>Related functional requirements</th>
<td>FR-ACC-01, FR-ACC-02, FR-ACC-03, FR-ACC-04, FR-ACC-05</td>
</tr>
<tr>
<th>Parameters</th>
<td><ul>
<li><p>User name</p></li>
<li><p>Email</p></li>
<li><p>Password</p></li>
<li><p>Physical address</p></li>
<li><p>Phone number</p></li>
</ul></td>
</tr>
<tr>
<th>Returns</th>
<td>An account activation link to the email.</td>
</tr>
<tr>
<th>Preconditions</th>
<td><ul>
<li><p>There must be no existing user associated with the
email.</p></li>
<li><p>The physical address must be real address in MapBox.</p></li>
<li><p>The format of the phone number is correct</p></li>
<li><p><del>The emails entered by the users during account creations are
real and valid.</del> Reason: cannot be test in this system operation
without paying money to 3<sup>RD</sup> party.</p></li>
<li><p>The email address is in correct format.</p></li>
</ul></td>
</tr>
<tr>
<th>Post-conditions</th>
<td><ul>
<li><p>The account is created with the status of unactivated.</p></li>
<li><p>Create a unique, unguessable, time-limited, one-time-use
token.</p></li>
<li><p>Hash the token and store the hashed token and its association
with the customer account.</p></li>
<li><p>Send an email activation link embedeed with customer account id +
token to the customer email.</p></li>
</ul></td>
</tr>
</tbody>
</table>

### Customer account activation \[assigned\]

<table>
<colgroup>
<col style="width: 50%" />
<col style="width: 50%" />
</colgroup>
<thead>
<tr>
<th>System Operation</th>
<th>Customer account activation</th>
</tr>
</thead>
<tbody>
<tr>
<th>Related functional requirements</th>
<td>FR-ACC-05</td>
</tr>
<tr>
<th>Parameters</th>
<td><ul>
<li><p>Customer account email</p></li>
<li><p>Activation token</p></li>
</ul></td>
</tr>
<tr>
<th>Returns</th>
<td><p>Customer account’s details:</p>
<ul>
<li><p>User name</p></li>
<li><p>Email</p></li>
<li><p>Password</p></li>
<li><p>Physical address</p></li>
<li><p>Phone number</p></li>
<li><p>Logging the customer into his/her account.</p></li>
</ul></td>
</tr>
<tr>
<th>Preconditions</th>
<td><ul>
<li><p>There must be a “Unactivated” customer account associated with
the customer account email.</p></li>
<li><p>There must be a valid (not expired) activation token associcated
with the account.</p></li>
<li><p>The customer’s activation token must match the database’s
activation token.</p></li>
</ul></td>
</tr>
<tr>
<th>Post-conditions</th>
<td><p>-Remove the activation token</p>
<p>-Change the customer account status to “Active”</p></td>
</tr>
</tbody>
</table>

### Viewing customer account \[assigned\]

<table>
<colgroup>
<col style="width: 50%" />
<col style="width: 50%" />
</colgroup>
<thead>
<tr>
<th>System Operation</th>
<th>Viewing customer account</th>
</tr>
</thead>
<tbody>
<tr>
<th>Related functional requirements</th>
<td>FR-ACC-06</td>
</tr>
<tr>
<th>Parameters</th>
<td><ul>
<li><p><del>Customer account’s email</del></p></li>
<li><p>Customer account’s ID</p></li>
</ul></td>
</tr>
<tr>
<th>Returns</th>
<td><p>Customer account’s details:</p>
<ul>
<li><p>User name</p></li>
<li><p>Email</p></li>
<li><p>Password</p></li>
<li><p>Physical address</p></li>
<li><p>Phone number</p></li>
</ul></td>
</tr>
<tr>
<th>Preconditions</th>
<td><ul>
<li><p>The actors of this system operation must be: the logged-in user
of the account.</p></li>
</ul></td>
</tr>
<tr>
<th>Post-conditions</th>
<td></td>
</tr>
</tbody>
</table>

### Updating customer account \[assigned\]

<table>
<colgroup>
<col style="width: 50%" />
<col style="width: 50%" />
</colgroup>
<thead>
<tr>
<th>System Operation</th>
<th>Updating customer account</th>
</tr>
</thead>
<tbody>
<tr>
<th>Related functional requirements</th>
<td>FR-ACC-07</td>
</tr>
<tr>
<th>Parameters</th>
<td><ul>
<li><p>Name</p></li>
<li><p>Physical address</p></li>
</ul></td>
</tr>
<tr>
<th>Returns</th>
<td><p>Customer account’s details:</p>
<ul>
<li><p>User name</p></li>
<li><p>Email</p></li>
<li><p>Password</p></li>
<li><p>Physical address</p></li>
<li><p>Phone number</p></li>
</ul></td>
</tr>
<tr>
<th>Preconditions</th>
<td><ul>
<li><p>The actors of this system operation must be: the logged-in user
of the account.</p></li>
<li><p>The physical address must be real address on MapBox.</p></li>
</ul></td>
</tr>
<tr>
<th>Post-conditions</th>
<td>The customer account is updated</td>
</tr>
</tbody>
</table>

### Changing account password \[assigned\]

<table>
<colgroup>
<col style="width: 50%" />
<col style="width: 50%" />
</colgroup>
<thead>
<tr>
<th>System Operation</th>
<th>Changing customer account password</th>
</tr>
</thead>
<tbody>
<tr>
<th>Related functional requirements</th>
<td>FR-ACC-08, FR-ACC-17</td>
</tr>
<tr>
<th>Parameters</th>
<td><ul>
<li><p>Old password</p></li>
<li><p>New password</p></li>
</ul></td>
</tr>
<tr>
<th>Returns</th>
<td>Success/failure</td>
</tr>
<tr>
<th>Preconditions</th>
<td><ul>
<li><p>The actors of this system operation must be: the logged-in user
of the account.</p></li>
<li><p>The inputed old password must match the current password of the
customer account.</p></li>
</ul></td>
</tr>
<tr>
<th>Post-conditions</th>
<td>The customer account’s password is updated.</td>
</tr>
</tbody>
</table>

### Viewing purchasing history \[assigned\]

<table>
<colgroup>
<col style="width: 50%" />
<col style="width: 50%" />
</colgroup>
<thead>
<tr>
<th>System Operation</th>
<th>Viewing purchasing history</th>
</tr>
</thead>
<tbody>
<tr>
<th>Related functional requirements</th>
<td>FR-ACC-09</td>
</tr>
<tr>
<th>Parameters</th>
<td><ul>
<li><p>Customer account ID</p></li>
</ul></td>
</tr>
<tr>
<th>Returns</th>
<td>Customer’s orders displayed in chronological order with summary:
order number, creation date, status, and total money.</td>
</tr>
<tr>
<th>Preconditions</th>
<td><ul>
<li><p>The actors of this system operation must be: the logged-in user
of the account.</p></li>
</ul></td>
</tr>
<tr>
<th>Post-conditions</th>
<td></td>
</tr>
</tbody>
</table>

### Viewing an order’s detail \[assigned\]

<table>
<colgroup>
<col style="width: 50%" />
<col style="width: 50%" />
</colgroup>
<thead>
<tr>
<th>System Operation</th>
<th>Viewing an order’s detail</th>
</tr>
</thead>
<tbody>
<tr>
<th>Related functional requirements</th>
<td>FR-ACC-10, FR-FUL-11</td>
</tr>
<tr>
<th>Parameters</th>
<td><ul>
<li><p>Customer account ID</p></li>
<li><p>Order ID</p></li>
</ul></td>
</tr>
<tr>
<th>Returns</th>
<td><p>Order details:</p>
<ul>
<li><p>Order number</p></li>
<li><p>Creation date</p></li>
<li><p>Status</p></li>
<li><p>Total order money</p></li>
<li><p>Details of each order line: product id, product name, quantity,
unit money, total money.</p></li>
<li><p>Delivery detail: Delivery address, receiver phone number,
receiver name</p></li>
</ul></td>
</tr>
<tr>
<th>Preconditions</th>
<td><ul>
<li><p>The actors of this system operation must be: the logged-in user
of the account having created this order.</p></li>
<li><p>There must be an existing order associated with the inputed order
id.</p></li>
</ul></td>
</tr>
<tr>
<th>Post-conditions</th>
<td></td>
</tr>
</tbody>
</table>

### Create reset password token

<table>
<colgroup>
<col style="width: 50%" />
<col style="width: 50%" />
</colgroup>
<thead>
<tr>
<th>System Operation</th>
<th>Customer account reset password</th>
</tr>
</thead>
<tbody>
<tr>
<th>Related functional requirements</th>
<td>FR-ACC-11</td>
</tr>
<tr>
<th>Parameters</th>
<td>Customer email address</td>
</tr>
<tr>
<th>Returns</th>
<td>Success/fail</td>
</tr>
<tr>
<th>Preconditions</th>
<td>There must be an “Active” customer account associated with the
customer account ID</td>
</tr>
<tr>
<th>Post-conditions</th>
<td><ul>
<li><p>Create a unique, unguessable, time-limited, one-time-use
token.</p></li>
<li><p>Hash the token and store the hashed token and its association
with the customer account.</p></li>
<li><p>Send an email reset password link embedeed with customer account
id + token to the customer email.</p></li>
<li><p>If a password reset token for this account already exist,
invalidate that token.</p></li>
</ul></td>
</tr>
</tbody>
</table>

### Resetting password

<table>
<colgroup>
<col style="width: 50%" />
<col style="width: 50%" />
</colgroup>
<thead>
<tr>
<th>System Operation</th>
<th>Customer account reset password</th>
</tr>
</thead>
<tbody>
<tr>
<th>Related functional requirements</th>
<td>FR-ACC-11</td>
</tr>
<tr>
<th>Parameters</th>
<td><ul>
<li><p>Customer account ID</p></li>
<li><p>New password</p></li>
<li><p>Confirmed password</p></li>
<li><p>Password reset token</p></li>
</ul></td>
</tr>
<tr>
<th>Returns</th>
<td>Success/fail</td>
</tr>
<tr>
<th>Preconditions</th>
<td><ul>
<li><p>There must be an “Active” customer account associated with the
customer account ID.</p></li>
<li><p>There must be a valid (not expired) password reset token
associated with the customer account and it must match the password
reset token sent by the user.</p></li>
<li><p>New password must match the confirmed password.</p></li>
</ul></td>
</tr>
<tr>
<th>Post-conditions</th>
<td><ul>
<li><p>Update the customer account password</p></li>
<li><p>Remove the password reset token.</p></li>
</ul></td>
</tr>
</tbody>
</table>

### Creating a new employee account \[assigned\]

<table>
<colgroup>
<col style="width: 50%" />
<col style="width: 50%" />
</colgroup>
<thead>
<tr>
<th>System Operation</th>
<th>Creating a new employee account</th>
</tr>
</thead>
<tbody>
<tr>
<th>Related functional requirements</th>
<td>FR-ACC-18</td>
</tr>
<tr>
<th>Parameters</th>
<td><p>Employee details:</p>
<ul>
<li><p>Employee name</p></li>
<li><p>Image</p></li>
<li><p>Role</p></li>
<li><p>Email</p></li>
<li><p>Phone</p></li>
<li><p>Address</p></li>
</ul></td>
</tr>
<tr>
<th>Returns</th>
<td>Employee details</td>
</tr>
<tr>
<th>Preconditions</th>
<td><ul>
<li><p>There must not be an existing employee with the inputed
Email.</p></li>
</ul></td>
</tr>
<tr>
<th>Post-conditions</th>
<td>Employee account is created.</td>
</tr>
</tbody>
</table>

### Adding book to cart \[assign\]

<table>
<colgroup>
<col style="width: 50%" />
<col style="width: 50%" />
</colgroup>
<thead>
<tr>
<th>System Operation</th>
<th>Adding book to cart</th>
</tr>
</thead>
<tbody>
<tr>
<th>Related functional requirements</th>
<td>FR-CART-01, FR-CART-02, FR-CART-03, FR-CART-04, FR-CART-05,
FR-CART-06, FR-CART-07, FR-CART-12</td>
</tr>
<tr>
<th>Parameters</th>
<td><ul>
<li><p>Customer account ID</p></li>
<li><p>Book ID</p></li>
<li><p>Quantity</p></li>
</ul></td>
</tr>
<tr>
<th>Returns</th>
<td><p>Success</p>
<p>Or Failure:</p>
<ul>
<li><p>Requested quantity exceeds Available-To-Sell stock
(ATS).</p></li>
<li><p>System encounters an unexpected error</p></li>
<li><p>The book exceeds the quantity limit per book.</p></li>
<li><p>The number of distinct books exceeds the cart limit.</p></li>
<li><p>The number of books exceeds the cart limit.</p></li>
</ul></td>
</tr>
<tr>
<th>Preconditions</th>
<td><ul>
<li><p>The customer must log into his/her account.</p></li>
<li><p>There must be an existing book associated with the inputed book
ID.</p></li>
<li><p>The book must not exceed the quantity limit per book.</p></li>
<li><p>The number of distinct books must not exceed the cart
limit.</p></li>
<li><p>The number of books must not exceed the cart limit.</p></li>
<li><p>The current copies of the book in the cart + the new quantity
must not exceed the ATS of the book.</p></li>
</ul></td>
</tr>
<tr>
<th>Post-conditions</th>
<td><ul>
<li><p>If the book is added to cart the first time, add the book to cart
with the inputed quantity.</p></li>
<li><p>If the book is already added to cart, rasing the quantity by the
inputed quantity.</p></li>
</ul></td>
</tr>
</tbody>
</table>

### Viewing cart \[assigned\]

<table>
<colgroup>
<col style="width: 50%" />
<col style="width: 50%" />
</colgroup>
<thead>
<tr>
<th>System Operation</th>
<th>Viewing cart</th>
</tr>
</thead>
<tbody>
<tr>
<th>Related functional requirements</th>
<td>FR-ACC-09, FR-ACC-08</td>
</tr>
<tr>
<th>Parameters</th>
<td>Customer account ID</td>
</tr>
<tr>
<th>Returns</th>
<td><p>Each cart line shall show:</p>
<ul>
<li><p>Book cover</p></li>
<li><p>Title</p></li>
<li><p>Authors</p></li>
<li><p>Unit price</p></li>
<li><p>Quantity</p></li>
<li><p>Item line total</p></li>
<li><p>Subtotal for the cart</p></li>
<li><p>Total to pay for the cart</p></li>
</ul></td>
</tr>
<tr>
<th>Preconditions</th>
<td><ul>
<li><p>The customer must log into his/her account.</p></li>
</ul></td>
</tr>
<tr>
<th>Post-conditions</th>
<td><p>Revalidate availability, status and price of added books when the
cart is viewed:</p>
<ul>
<li><p>If a price changes after a title is added, the cart shall show
the new price with a notice before checkout.</p></li>
<li><p>If an in-cart book exceeds the Available-To-Sell (ATS), the
system must notify the users having added the book. The unavailable book
line in customer’s cart shall be flagged as out of stock and show the
current ATS.</p></li>
</ul></td>
</tr>
</tbody>
</table>

### Modifying cart \[assigned\]

<table>
<colgroup>
<col style="width: 50%" />
<col style="width: 50%" />
</colgroup>
<thead>
<tr>
<th>System Operation</th>
<th>Modifying cart</th>
</tr>
</thead>
<tbody>
<tr>
<th>Related functional requirements</th>
<td>FR-ACC-10, FR-ACC-11</td>
</tr>
<tr>
<th>Parameters</th>
<td><p>Customer account ID</p>
<p>Modification on each book line:</p>
<ul>
<li><p>New quantity</p></li>
<li><p>Or remove the book line?</p></li>
</ul></td>
</tr>
<tr>
<th>Returns</th>
<td><p>The details of updated cart, where each cart line shall show:</p>
<ul>
<li><p>Book cover</p></li>
<li><p>Title</p></li>
<li><p>Authors</p></li>
<li><p>Unit price</p></li>
<li><p>Quantity</p></li>
<li><p>Item line total</p></li>
<li><p>Subtotal for the cart</p></li>
<li><p>Total to pay for the cart</p></li>
</ul></td>
</tr>
<tr>
<th>Preconditions</th>
<td><ul>
<li><p>The customer must log into his/her account.</p></li>
<li><p>If the customer increase quantity of a bookline, the current
copies of the book in the cart + the new quantity must not exceed the
ATS of the book.</p></li>
</ul></td>
</tr>
<tr>
<th>Post-conditions</th>
<td>The system must immediately recalculate, display the updated
line-item subtotal, the cart subtotal and total.</td>
</tr>
</tbody>
</table>

### Checking out a cart \[assigned\]

<table>
<colgroup>
<col style="width: 50%" />
<col style="width: 50%" />
</colgroup>
<thead>
<tr>
<th>System Operation</th>
<th>Checking out a cart</th>
</tr>
</thead>
<tbody>
<tr>
<th>Related functional requirements</th>
<td>FR-INV-05</td>
</tr>
<tr>
<th>Parameters</th>
<td><ul>
<li><p>Customer account ID</p></li>
</ul></td>
</tr>
<tr>
<th>Returns</th>
<td>Allowed/Not allowed</td>
</tr>
<tr>
<th>Preconditions</th>
<td><ul>
<li><p>The customer must log into his/her account.</p></li>
<li><p>His/her cart must not be empty.</p></li>
<li><p>No book line exceeds the Available-To-Sell (ATS).</p></li>
</ul></td>
</tr>
<tr>
<th>Post-conditions</th>
<td><p>-An order is created from user cart information and its status is
“Unpaid”.</p>
<p>-Cart is emptied</p>
<p>-If a book line exceeds the Available-To-Sell (ATS), the system must
mark that book line with the following information:</p>
<ul>
<li><p>Reasons for being unable to purchase the book line</p></li>
<li><p>Current ATS for the book line</p></li>
<li><p>In addition to that, system must block the checkout capability
until the customer fixes the unprocessable cart line (remove it, reduce
quantity).</p></li>
</ul></td>
</tr>
</tbody>
</table>

### Collecting delivery information for order checkout \[assigned\]

<table>
<colgroup>
<col style="width: 50%" />
<col style="width: 50%" />
</colgroup>
<thead>
<tr>
<th>System Operation</th>
<th>Collecting delivery information for order checkout</th>
</tr>
</thead>
<tbody>
<tr>
<th>Related functional requirements</th>
<td>FR-ORD-01, FR-ORD-04, FR-ORD-05</td>
</tr>
<tr>
<th>Parameters</th>
<td><ul>
<li><p>Customer account ID</p></li>
<li><p>Order ID</p></li>
<li><p>Receiver name</p></li>
<li><p>Delivery address</p></li>
<li><p>Receiver phone</p></li>
</ul></td>
</tr>
<tr>
<th>Returns</th>
<td>Success/Fail</td>
</tr>
<tr>
<th>Preconditions</th>
<td><ul>
<li><p>The customer must log into his/her account.</p></li>
<li><p>There must be an “Unpaid” order associated with the Order ID and
this order must be created by the customer.</p></li>
<li><p>The physical address must be real address in MapBox.</p></li>
<li><p>The inputed phone must be in correct phone format.</p></li>
<li><p>No book line exceeds the Available-To-Sell (ATS).</p></li>
</ul></td>
</tr>
<tr>
<th>Post-conditions</th>
<td><p>-The order is set with delivery information.</p>
<p>-Calculating the delivery fee and update the order total pay.</p>
<p>-If a book line exceeds the Available-To-Sell (ATS), the system must
stop the customer from entering the payment information and require the
customer to perform order line reconcilation within the time limit. But
still set the delivery information to the order and update the total
pay.</p>
<p>-If no book line exceeds the Available-To-Sell, interact with Stripe
to create a payment session. Retrieve payment UI url from Stripe,
redirecting the customer to the payment UI URL.</p></td>
</tr>
</tbody>
</table>

### Order payment

<table>
<colgroup>
<col style="width: 50%" />
<col style="width: 50%" />
</colgroup>
<thead>
<tr>
<th>System Operation</th>
<th>Order payment</th>
</tr>
</thead>
<tbody>
<tr>
<th>Related functional requirements</th>
<td>FR-ORD-06, FR-ORD-08, FR-INV-04, FR-FUL-04, FR-PAY-02, FR-PAY-03,
FR-PAY-04</td>
</tr>
<tr>
<th>Parameters</th>
<td><p>-Payment amount</p>
<p>-Order id</p>
<p>-Payment status</p>
<p>-Currency</p></td>
</tr>
<tr>
<th>Returns</th>
<td><p><del>The review their orders before confirming the
purchase:</del></p>
<ul>
<li><p><del>The details of each book line</del></p></li>
<li><p><del>Subtotal pay</del></p></li>
<li><p><del>Delivery fee</del></p></li>
<li><p><del>Total pay</del></p></li>
</ul></td>
</tr>
<tr>
<th>Preconditions</th>
<td><p>-There must be an existing order associated with the Order ID
with status “Unpaid”</p>
<p>-The payment status must be successful 🡺 the customer is successfully
charged for the order.</p>
<p>-Currency must be USD</p>
<p>-Payment amount= order items price + delivery fee</p>
<p>- No book line becomes unavailable before finishing the
charging.</p></td>
</tr>
<tr>
<th>Post-conditions</th>
<td><p>-If payment succeeeds:</p>
<ul>
<li><p>Change the order status to “Confirmed”.</p></li>
<li><p>Create a financial record for that charge.</p></li>
<li><p>Create reservations for the order and decrease the
Available-To-Sell (ATS) accordingly.</p></li>
<li><p>Uniformly distribute the order packaging workload among its
fulfillment staffs and notify the fulfillment staff <strong>[not done:
idea, criteria, algorithms for uniform distribution]</strong>.</p></li>
<li><p>Notify the customer about the success of the payment.</p></li>
</ul>
<p>-If payment fails:</p>
<ul>
<li><p>Refuse to confirm the order (no reservations, changing status to
“Confirmed”).</p></li>
<li><p>Notify the customer about the payment failure and the time limit
for payment reconcilation before order removal.</p></li>
</ul>
<p>-If a book line becomes unavailable before finishing the charging,
the system must:</p>
<ul>
<li><p>Refuse the confirmation of the order (no reservations, changing
status to “Confirmed”).</p></li>
<li><p>Stripe must not charge the customer.</p></li>
<li><p>List affected lines with updated Available-To-Sell
(ATS).</p></li>
<li><p>Require customer to perform order line reconcilation (remove or
reduce the quantity of the book line).</p></li>
<li><p>Notify the customer about the time limit for order line
reconcilation.</p></li>
</ul></td>
</tr>
</tbody>
</table>

### Order line reconcilation \[assigned\]

<table>
<colgroup>
<col style="width: 50%" />
<col style="width: 50%" />
</colgroup>
<thead>
<tr>
<th>System Operation</th>
<th>Order line reconcilation</th>
</tr>
</thead>
<tbody>
<tr>
<th>Related functional requirements</th>
<td>FR-ORD-13, FR-ORD-12, FR-ORD-08, FR-PAY-05</td>
</tr>
<tr>
<th>Parameters</th>
<td><p>-Customer account ID</p>
<p>-Order ID</p>
<p>-Modification on each book line:</p>
<ul>
<li><p>New quantity</p></li>
<li><p>Or remove the book line?</p></li>
</ul></td>
</tr>
<tr>
<th>Returns</th>
<td><p>The details of updated order, where each order line shall
show:</p>
<ul>
<li><p>Book cover</p></li>
<li><p>Title</p></li>
<li><p>Authors</p></li>
<li><p>Unit price</p></li>
<li><p>Quantity</p></li>
<li><p>Item line total</p></li>
<li><p>Available-To-Sell</p></li>
</ul>
<p>-Subtotal for the cart</p>
<p>-Total to pay for the cart</p></td>
</tr>
<tr>
<th>Preconditions</th>
<td><ul>
<li><p>The customer must log into his/her account.</p></li>
<li><p>There must be an existing order associated with the Order ID.
This Order must be created by the customer and its status is
“Unpaid”.</p></li>
<li><p>The Order’s delivery information and payment information is
already collected.</p></li>
<li><p>The quantity of each must not exceed the ATS of the
book.</p></li>
</ul></td>
</tr>
<tr>
<th>Post-conditions</th>
<td><p>-For each change on the book line, the system must immediately
re-calculate, display the updated line-item subtotal, the order
subtotal, total, calculating the delivery fee and update the order total
pay.</p>
<p>-On successful reconcilation:</p>
<ul>
<li><p>Interacting with Stripe to create a payment session. Retrieve
payment UI url from Stripe, redirecting the customer to the payment UI
URL.</p></li>
</ul></td>
</tr>
</tbody>
</table>

### Cancelling an order \[assigned\] \[food for thought: functional requirement vs system operation\]

<table>
<colgroup>
<col style="width: 50%" />
<col style="width: 50%" />
</colgroup>
<thead>
<tr>
<th>System Operation</th>
<th>Cancelling an order</th>
</tr>
</thead>
<tbody>
<tr>
<th>Related functional requirements</th>
<td>FR-ORD-10, FR-ORD-11, FR-PAY-07, FR-INV-06</td>
</tr>
<tr>
<th>Parameters</th>
<td><p>-Cancellation Type: “Customer Cancellation”, “Packaging
Termination”, “Delivery Termination”</p>
<p>-If Cancellation Type is “Customer Cancellation”:</p>
<ul>
<li><p>Customer ID</p></li>
<li><p>Order ID</p></li>
</ul>
<p>- If Cancellation Type is “Packaging Termination”:</p>
<ul>
<li><p>Fulfillment staff ID</p></li>
<li><p>Order ID</p></li>
<li><p>Reason for termination</p></li>
</ul>
<p>-If Cancellation Type is “Delivery Termination”:</p>
<ul>
<li><p>Carrier ID</p></li>
<li><p>Order ID</p></li>
<li><p>Reason for termination</p></li>
</ul></td>
</tr>
<tr>
<th>Returns</th>
<td>Success/Fail</td>
</tr>
<tr>
<th>Preconditions</th>
<td><p>-If the actor is the customer:</p>
<ul>
<li><p>The customer must log into his/her account.</p></li>
</ul>
<ul>
<li><p>There must be an existing order associated with the Order ID.
This Order must be created by the customer.</p></li>
<li><p>The order status must be before “Ready for delivery”</p></li>
</ul>
<p>-If the actor is the fulfillment staff (Packaging Termination):</p>
<ul>
<li><p>The fullfilment staff must log into his/her account.</p></li>
</ul>
<ul>
<li><p>There must be an existing order associated with the Order ID.
This Order’s packaging task must be assigned to the staff and its status
is “Being packaged”.</p></li>
</ul>
<p>-If the actor is a carrier (Delivery Termination):</p>
<ul>
<li><p>The carrier must log into his/her account.</p></li>
<li><p>There must be an existing order associated with the Order ID.
This Order’s delivery task must be assigned to the carrier and its
status is “Being delivered”.</p></li>
</ul></td>
</tr>
<tr>
<th>Post-conditions</th>
<td><ul>
<li><p>The order’s status is upated to “Cancelled”.</p></li>
<li><p>The stock reservations for that order must be released and the
according Avaliable-To-Sell for each book line must be increased
respectively.</p></li>
<li><p>The customer is refunded. A finiancial record for the refund is
created and associated with the order.</p></li>
<li><p>The customer is notified about the cancellation (reason for
cancellation) and the refund.</p></li>
<li><p>If the order cancellation is activated by the customer, the
customer must be responsible for the Stripe fee. Otherwise, the
bookstore will.</p></li>
</ul></td>
</tr>
</tbody>
</table>

### Creating cycle count task \[assigned\]

<table>
<colgroup>
<col style="width: 50%" />
<col style="width: 50%" />
</colgroup>
<thead>
<tr>
<th>System Operation</th>
<th>Creating cycle count task</th>
</tr>
</thead>
<tbody>
<tr>
<th>Related functional requirements</th>
<td>FR-INV-07, FR-INV-08, FR-INV-09, FR-INV-10, FR-INV-11</td>
</tr>
<tr>
<th>Parameters</th>
<td><ul>
<li><p>Inventory Manager ID</p></li>
<li><p>Book ISBN</p></li>
</ul></td>
</tr>
<tr>
<th>Returns</th>
<td>Success/Fail</td>
</tr>
<tr>
<th>Preconditions</th>
<td><ul>
<li><p>There must be an existing active Inventory Manager account
associated with the inputed inventory manager id.</p></li>
<li><p>The inventory manager must log into his/her account.</p></li>
<li><p>There must be an existing book associated with the ISBN.</p></li>
<li><p>Only one active count task shall exist per ISBN</p></li>
</ul></td>
</tr>
<tr>
<th>Post-conditions</th>
<td><p>-Create a cycle counting task and record its creation time.</p>
<p>-Uniformally and automatically assign the count task to an active
warehouse staff.</p>
<p>- Immediately calculate and record:</p>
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
<p>- Any <em><strong><u>open</u></strong></em> orders with order lines
for that book title will be:</p>
<ul>
<li><p><del>If the order’s status is “Confirmed”, increase the number of
cycle-counting stalling by one. The order will not be assigned to the
fulfillment staff until all related count tasks are
finished.</del></p></li>
<li><p>If the order’s status is “Being packaged”, increase the number of
cycle-counting stalling by one. The fulfillment staff will be notified
that the order is stalled and further interactions (picking, packaging
termination) will be refused. If the number of cycle-couting of the
order is intitally 0, then mark the packaging task of that order as
“Stalling”</p></li>
</ul></td>
</tr>
</tbody>
</table>

### Performing cycle-couting task \[assigned\]

<table>
<colgroup>
<col style="width: 50%" />
<col style="width: 50%" />
</colgroup>
<thead>
<tr>
<th>System Operation</th>
<th>Performing cycle-couting task</th>
</tr>
</thead>
<tbody>
<tr>
<th>Related functional requirements</th>
<td>FR-INV-12, FR-INV-13</td>
</tr>
<tr>
<th>Parameters</th>
<td><ul>
<li><p>Warehouse staff ID</p></li>
<li><p>Cycle-counting task ID</p></li>
<li><p>Counted quantity</p></li>
</ul></td>
</tr>
<tr>
<th>Returns</th>
<td>Success/Failure</td>
</tr>
<tr>
<th>Preconditions</th>
<td><ul>
<li><p>The warehouse staff must log into her/his account.</p></li>
<li><p>There must be an active warehouse staff account associated with
the inputed warehouse staff ID.</p></li>
<li><p>There must be a cycle-couting task associated with the inputed
cycle-counting task ID and the task status is “Open”.</p></li>
<li><p>The count task must be assigned to the warehouse staff</p></li>
<li><p>The counted quantity must be non-negative.</p></li>
</ul></td>
</tr>
<tr>
<th>Post-conditions</th>
<td><p>-The cycle-counting task’s status is updated to “Closed”.</p>
<p>-The corresponding cycle-couting task report is created:</p>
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
</ul>
<p>- The number of cycle-couting stalling of orders stalled by the count
task is reduced by 1. If the value is dropped to 0:</p>
<ul>
<li><p><del>If the order’s status is “Confirmed”, uniformally and
automatically assign packaging task to a warehouse staff.</del></p></li>
<li><p>If the order’s status is “Being packaged”, mark the status of the
packaging task as open, notify the assigned warehouse staff to resume
the packaging task.</p></li>
</ul>
<p>-Notify the Inventory Manager about the cycle-counting task
report.</p></td>
</tr>
</tbody>
</table>

### Approving/Rejecting cycle-counting tasking report \[assigned\]

<table>
<colgroup>
<col style="width: 50%" />
<col style="width: 50%" />
</colgroup>
<thead>
<tr>
<th>System Operation</th>
<th>Approving/Rejecting cycle-counting tasking report</th>
</tr>
</thead>
<tbody>
<tr>
<th>Related functional requirements</th>
<td>FR-INV-14</td>
</tr>
<tr>
<th>Parameters</th>
<td><ul>
<li><p>Inventory Manager ID</p></li>
<li><p>Approve or reject</p></li>
<li><p>Cycle-counting task report ID</p></li>
</ul></td>
</tr>
<tr>
<th>Returns</th>
<td></td>
</tr>
<tr>
<th>Preconditions</th>
<td><ul>
<li><p>There must be an existing active Inventory Manager account
associated with the inputed inventory manager id.</p></li>
<li><p>The inventory manager must log into his/her account.</p></li>
<li><p>There must an open cycle counting task report associated with the
cycle-counting task report ID.</p></li>
</ul></td>
</tr>
<tr>
<th>Post-conditions</th>
<td><p>-On approval: The system must update the physical stock, ATS
according to the variance of the cycle count task. The system records
the state of the count task as approved</p>
<p>-On rejection: The system records the state of the count task report
as rejected</p></td>
</tr>
</tbody>
</table>

### Replenish the stock \[assigned\]

<table>
<colgroup>
<col style="width: 50%" />
<col style="width: 50%" />
</colgroup>
<thead>
<tr>
<th>System Operation</th>
<th>Replenish the stock</th>
</tr>
</thead>
<tbody>
<tr>
<th>Related functional requirements</th>
<td>FR-INV-17</td>
</tr>
<tr>
<th>Parameters</th>
<td><ul>
<li><p>Inventory Manager ID</p></li>
<li><p>ISBN</p></li>
<li><p>Increase amount</p></li>
</ul></td>
</tr>
<tr>
<th>Returns</th>
<td></td>
</tr>
<tr>
<th>Preconditions</th>
<td><ul>
<li><p>There must be an existing active Inventory Manager account
associated with the inputed inventory manager id.</p></li>
<li><p>The inventory manager must log into his/her account.</p></li>
<li><p>There must be an existing book associated with the inputed
ISBN.</p></li>
<li><p>The increase amount must be greater than 0.</p></li>
</ul></td>
</tr>
<tr>
<th>Post-conditions</th>
<td>The book’s physical stocks of books its ATS are updated
accordingly.</td>
</tr>
</tbody>
</table>

### Viewing book details \[assigned\]

<table>
<colgroup>
<col style="width: 50%" />
<col style="width: 50%" />
</colgroup>
<thead>
<tr>
<th>System Operation</th>
<th>Viewing book details</th>
</tr>
</thead>
<tbody>
<tr>
<th>Related functional requirements</th>
<td>FR-DIS-04</td>
</tr>
<tr>
<th>Parameters</th>
<td><p>If the actor is a customer:</p>
<ul>
<li><p>Book ID</p></li>
</ul>
<p>If the actor is an Inventory Manager:</p>
<ul>
<li><p>Book ID</p></li>
<li><p>Book title</p></li>
<li><p>Account ID</p></li>
</ul></td>
</tr>
<tr>
<th>Returns</th>
<td><p>-If the actor is customer, show the user-facing details of the
requested book:</p>
<ul>
<li><p>Book cover</p></li>
<li><p>Book title</p></li>
<li><p>Author’s names</p></li>
<li><p>Product details: Publiser, Publication date, Edition, Language,
Page Count, ISBN-13, ISBN-10.</p></li>
<li><p>Category</p></li>
<li><p>Price</p></li>
<li><p>Book overview</p></li>
<li><p>About authors</p></li>
<li><p>Status</p></li>
</ul>
<p>-If the actor is inventory manager, show the same book details as the
customer but with additional information:</p>
<ul>
<li><p>Physical stock</p></li>
<li><p>Reserved stock</p></li>
<li><p>Available To Sell</p></li>
</ul></td>
</tr>
<tr>
<th>Preconditions</th>
<td><ul>
<li><p>The actor must either be a customer or an Inventory
Manager.</p></li>
<li><p>If the actor is an Inventory Manager, there must an active
inventory manager account associated with the input Account ID. The
manager must log into his account.</p></li>
</ul></td>
</tr>
<tr>
<th>Post-conditions</th>
<td></td>
</tr>
</tbody>
</table>

### Searching book by title \[assigned\]

<table>
<colgroup>
<col style="width: 50%" />
<col style="width: 50%" />
</colgroup>
<thead>
<tr>
<th>System Operation</th>
<th>Searching book by title</th>
</tr>
</thead>
<tbody>
<tr>
<th>Related functional requirements</th>
<td>FR-DIS-01</td>
</tr>
<tr>
<th>Parameters</th>
<td><ul>
<li><p>Title</p></li>
</ul></td>
</tr>
<tr>
<th>Returns</th>
<td><p>-A list of brief book overviews that closely match the inputed
title <strong><u>[not done: how to impelement search by title, ideas,
critera, algorithms]</u></strong>:</p>
<ul>
<li><p>Book title</p></li>
<li><p>Book cover</p></li>
<li><p>First author’s name</p></li>
<li><p>Price</p></li>
<li><p>Status</p></li>
</ul>
<p>Ref: [3]</p></td>
</tr>
<tr>
<th>Preconditions</th>
<td>.</td>
</tr>
<tr>
<th>Post-conditions</th>
<td></td>
</tr>
</tbody>
</table>

### Advanced book searching \[assigned\]

<table>
<colgroup>
<col style="width: 50%" />
<col style="width: 50%" />
</colgroup>
<thead>
<tr>
<th>System Operation</th>
<th>Advanced book searching</th>
</tr>
</thead>
<tbody>
<tr>
<th>Related functional requirements</th>
<td>FR-DIS-02</td>
</tr>
<tr>
<th>Parameters</th>
<td><ul>
<li><p>OR/AND Title</p></li>
</ul>
<ul>
<li><p>OR/AND Author</p></li>
<li><p>OR/AND ISBN</p></li>
<li><p>OR/AND Publisher</p></li>
<li><p>OR/AND Publication date</p></li>
</ul></td>
</tr>
<tr>
<th>Returns</th>
<td><p>-A list of brief book overviews that matched the search
<strong><u>[not done: how to impelement advanced search, ideas, critera,
algorithms]</u></strong>:</p>
<ul>
<li><p>Book title</p></li>
<li><p>Book cover</p></li>
<li><p>First author’s name</p></li>
<li><p>Price</p></li>
<li><p>Status</p></li>
</ul>
<p>Ref: [3]</p></td>
</tr>
<tr>
<th>Preconditions</th>
<td></td>
</tr>
<tr>
<th>Post-conditions</th>
<td></td>
</tr>
</tbody>
</table>

### Browsing by product categories \[assigned\]

<table>
<colgroup>
<col style="width: 50%" />
<col style="width: 50%" />
</colgroup>
<thead>
<tr>
<th>System Operation</th>
<th>Browsing by product categories</th>
</tr>
</thead>
<tbody>
<tr>
<th>Related functional requirements</th>
<td>FR-DIS-02</td>
</tr>
<tr>
<th>Parameters</th>
<td><ul>
<li><p>Book category code</p></li>
</ul></td>
</tr>
<tr>
<th>Returns</th>
<td><p>-Sub-categories (heading, code) of the inputed book category
code</p>
<p>-Initiating advanced book searching via book category, a list of
brief book overviews that matched the search:</p>
<ul>
<li><p>Book title</p></li>
<li><p>Book cover</p></li>
<li><p>First author’s name</p></li>
<li><p>Price</p></li>
<li><p>Status</p></li>
</ul>
<p>Ref: [4]</p></td>
</tr>
<tr>
<th>Preconditions</th>
<td><ul>
<li><p>There must be an existing book category associated with the
inputed category code.</p></li>
</ul></td>
</tr>
<tr>
<th>Post-conditions</th>
<td></td>
</tr>
</tbody>
</table>

### Viewing open assigned packaging tasks \[assigned\]

<table>
<colgroup>
<col style="width: 50%" />
<col style="width: 50%" />
</colgroup>
<thead>
<tr>
<th>System Operation</th>
<th>Viewing assigned packaging tasks</th>
</tr>
</thead>
<tbody>
<tr>
<th>Related functional requirements</th>
<td>FR-FUL-01</td>
</tr>
<tr>
<th>Parameters</th>
<td><ul>
<li><p>Fulfilment staff ID</p></li>
</ul></td>
</tr>
<tr>
<th>Returns</th>
<td><p>A brief list of open packaging tasks assigned to the fulfilment
staff ID dispalyed in chronological order:</p>
<ul>
<li><p>Creation time</p></li>
<li><p>Status</p></li>
<li><p>Order ID</p></li>
</ul></td>
</tr>
<tr>
<th>Preconditions</th>
<td><ul>
<li><p>There must be an active fulfilment staff account associated with
the inputed ID.</p></li>
<li><p>The staff must log into her/his account.</p></li>
</ul></td>
</tr>
<tr>
<th>Post-conditions</th>
<td></td>
</tr>
</tbody>
</table>

### Searching for assgined packaging tasks \[assigned\]

<table>
<colgroup>
<col style="width: 50%" />
<col style="width: 50%" />
</colgroup>
<thead>
<tr>
<th>System Operation</th>
<th>Searching for assgined packaging tasks</th>
</tr>
</thead>
<tbody>
<tr>
<th>Related functional requirements</th>
<td>FR-FUL-02</td>
</tr>
<tr>
<th>Parameters</th>
<td><ul>
<li><p>Fulfilment staff ID</p></li>
<li><p>OR/AND task id</p></li>
<li><p>OR/AND order id</p></li>
<li><p>OR/AND date range</p></li>
<li><p>OR/AND task status (stalling, completed, terminated,
open)</p></li>
</ul></td>
</tr>
<tr>
<th>Returns</th>
<td><p>A brief list of packaging tasks assigned to the fulfilment staff
ID dispalyed in chronological order:</p>
<ul>
<li><p>Creation time</p></li>
<li><p>Status</p></li>
<li><p>Order ID</p></li>
</ul></td>
</tr>
<tr>
<th>Preconditions</th>
<td><ul>
<li><p>There must be an active fulfilment staff account associated with
the inputed ID.</p></li>
<li><p>The staff must log into her/his account.</p></li>
</ul></td>
</tr>
<tr>
<th>Post-conditions</th>
<td></td>
</tr>
</tbody>
</table>

### View packaging task details \[assigned\]

<table>
<colgroup>
<col style="width: 50%" />
<col style="width: 50%" />
</colgroup>
<thead>
<tr>
<th>System Operation</th>
<th>View packaging task details</th>
</tr>
</thead>
<tbody>
<tr>
<th>Related functional requirements</th>
<td>FR-FUL-03</td>
</tr>
<tr>
<th>Parameters</th>
<td><ul>
<li><p>Fulfilment staff ID</p></li>
<li><p>Task id</p></li>
</ul></td>
</tr>
<tr>
<th>Returns</th>
<td><p>Details of the packaging task:</p>
<ul>
<li><p>Task ID</p></li>
<li><p>Order ID</p></li>
<li><p>Status</p></li>
<li><p>Details of each bookline in the order: book title, cover,
authors, ISBN, edition, quantities, pick status</p></li>
<li><p>Is stalling or not?</p></li>
</ul></td>
</tr>
<tr>
<th>Preconditions</th>
<td><ul>
<li><p>There must be an active fulfilment staff account associated with
the inputed ID.</p></li>
<li><p>The staff must log into her/his account.</p></li>
<li><p>The task must be assigned to the fulfilment staff</p></li>
</ul></td>
</tr>
<tr>
<th>Post-conditions</th>
<td></td>
</tr>
</tbody>
</table>

### Picking a book line \[assigned\]

<table>
<colgroup>
<col style="width: 50%" />
<col style="width: 50%" />
</colgroup>
<thead>
<tr>
<th>System Operation</th>
<th>Picking a book line</th>
</tr>
</thead>
<tbody>
<tr>
<th>Related functional requirements</th>
<td>FR-FUL-05</td>
</tr>
<tr>
<th>Parameters</th>
<td><ul>
<li><p>Fulfilment staff ID</p></li>
<li><p>Task ID</p></li>
<li><p>Book ID</p></li>
</ul></td>
</tr>
<tr>
<th>Returns</th>
<td>Success/Fail</td>
</tr>
<tr>
<th>Preconditions</th>
<td><ul>
<li><p>There must be an active fulfilment staff account associated with
the inputed ID.</p></li>
<li><p>The staff must log into her/his account.</p></li>
<li><p>The task must be assigned to the fulfilment staff</p></li>
<li><p>The book ID must belong to a book line within the order and that
book line must not be picked before.</p></li>
<li><p>The order of this packaging task is not stalled by any active
cycle count.</p></li>
</ul></td>
</tr>
<tr>
<th>Post-conditions</th>
<td><ul>
<li><p>The book line of the order in the packaging task is marked as
picked.</p></li>
<li><p>If the order of this tasked is stalled by opened cycle-couting
tasks. Refuse the picking and notify the staff about the
stalling.</p></li>
</ul></td>
</tr>
</tbody>
</table>

### Notifying the completion of packaging \[assigned\]

<table>
<colgroup>
<col style="width: 50%" />
<col style="width: 50%" />
</colgroup>
<thead>
<tr>
<th>System Operation</th>
<th>Notifying the completion of packaging</th>
</tr>
</thead>
<tbody>
<tr>
<th>Related functional requirements</th>
<td>FR-FUL-06</td>
</tr>
<tr>
<th>Parameters</th>
<td><ul>
<li><p>Fulfilment staff ID</p></li>
<li><p>Task ID</p></li>
</ul></td>
</tr>
<tr>
<th>Returns</th>
<td>Success/Fail</td>
</tr>
<tr>
<th>Preconditions</th>
<td><ul>
<li><p>There must be an active fulfilment staff account associated with
the inputed ID.</p></li>
<li><p>The staff must log into her/his account.</p></li>
<li><p>The task must be assigned to the fulfilment staff.</p></li>
<li><p>All the book line in the order of the task must be
picked.</p></li>
</ul></td>
</tr>
<tr>
<th>Post-conditions</th>
<td><ul>
<li><p>Record the end time of th packaging task.</p></li>
<li><p>Mark the packaging task’s status as “Completed”.</p></li>
<li><p>Update the order’s status to “Ready for delivery”</p></li>
<li><p>Uniformly distribute the order delivery workload among its
carriers and notify the carrier. <strong>[Not done: ideas, criteria,
algorithms for uniform distribution]</strong>.</p></li>
</ul></td>
</tr>
</tbody>
</table>

### Viewing open assigned delivery tasks \[assigned\]

<table>
<colgroup>
<col style="width: 50%" />
<col style="width: 50%" />
</colgroup>
<thead>
<tr>
<th>System Operation</th>
<th>Viewing open assigned delivery tasks</th>
</tr>
</thead>
<tbody>
<tr>
<th>Related functional requirements</th>
<td>FR-FUL-09</td>
</tr>
<tr>
<th>Parameters</th>
<td><ul>
<li><p>Carrier ID</p></li>
</ul></td>
</tr>
<tr>
<th>Returns</th>
<td><p>A brief list of open delivery tasks assigned to the carrier ID
dispalyed in chronological order:</p>
<ul>
<li><p>Creation time</p></li>
<li><p>Status</p></li>
<li><p>Order ID</p></li>
</ul></td>
</tr>
<tr>
<th>Preconditions</th>
<td><ul>
<li><p>There must be an active carrier account associated with the
inputed ID.</p></li>
<li><p>The carrier must log into her/his account.</p></li>
</ul></td>
</tr>
<tr>
<th>Post-conditions</th>
<td></td>
</tr>
</tbody>
</table>

### Searching for assgined delivery tasks \[assigned\]

<table>
<colgroup>
<col style="width: 50%" />
<col style="width: 50%" />
</colgroup>
<thead>
<tr>
<th>System Operation</th>
<th>Searching for assgined delivery tasks</th>
</tr>
</thead>
<tbody>
<tr>
<th>Related functional requirements</th>
<td>FR-FUL-09</td>
</tr>
<tr>
<th>Parameters</th>
<td><ul>
<li><p>Carrier ID</p></li>
<li><p>OR/AND task id</p></li>
<li><p>OR/AND order id</p></li>
<li><p>OR/AND date range</p></li>
<li><p>OR/AND task status</p></li>
</ul></td>
</tr>
<tr>
<th>Returns</th>
<td><p>A brief list of delivery tasks assigned to the carrier ID
dispalyed in chronological order:</p>
<ul>
<li><p>Creation time</p></li>
<li><p>Status</p></li>
<li><p>Order ID</p></li>
</ul></td>
</tr>
<tr>
<th>Preconditions</th>
<td><ul>
<li><p>There must be an active carrier account associated with the
inputed ID.</p></li>
<li><p>The carrier must log into her/his account.</p></li>
</ul></td>
</tr>
<tr>
<th>Post-conditions</th>
<td></td>
</tr>
</tbody>
</table>

### Viewing delivery task details \[assigned\]

<table>
<colgroup>
<col style="width: 50%" />
<col style="width: 50%" />
</colgroup>
<thead>
<tr>
<th>System Operation</th>
<th>View delivery task details</th>
</tr>
</thead>
<tbody>
<tr>
<th>Related functional requirements</th>
<td>FR-FUL-08</td>
</tr>
<tr>
<th>Parameters</th>
<td><ul>
<li><p>Carrier staff ID</p></li>
<li><p>Task id</p></li>
</ul></td>
</tr>
<tr>
<th>Returns</th>
<td><p>Details of the delivery task:</p>
<ul>
<li><p>Task ID</p></li>
<li><p>Order ID</p></li>
<li><p>Status</p></li>
<li><p>Delivery information: Receiver name, receiver phone number,
delivery address.</p></li>
</ul></td>
</tr>
<tr>
<th>Preconditions</th>
<td><ul>
<li><p>There must be an active carrier account associated with the
inputed ID.</p></li>
<li><p>The carier must log into her/his account.</p></li>
<li><p>The task must be assigned to the carrier.</p></li>
</ul></td>
</tr>
<tr>
<th>Post-conditions</th>
<td></td>
</tr>
</tbody>
</table>

### Notifying the completion of delivery \[assigned\]

<table>
<colgroup>
<col style="width: 50%" />
<col style="width: 50%" />
</colgroup>
<thead>
<tr>
<th>System Operation</th>
<th>Notifying the completion of delivery</th>
</tr>
</thead>
<tbody>
<tr>
<th>Related functional requirements</th>
<td>FR-FUL-10</td>
</tr>
<tr>
<th>Parameters</th>
<td><ul>
<li><p>Carrier ID</p></li>
<li><p>Task ID</p></li>
</ul></td>
</tr>
<tr>
<th>Returns</th>
<td>Success/Fail</td>
</tr>
<tr>
<th>Preconditions</th>
<td><ul>
<li><p>There must be an active carrier account associated with the
inputed ID.</p></li>
<li><p>The carrier must log into her/his account.</p></li>
<li><p>The task must be assigned to the carrier.</p></li>
</ul></td>
</tr>
<tr>
<th>Post-conditions</th>
<td><ul>
<li><p>Record the end time of the delivry task.</p></li>
<li><p>Mark the packaging task’s status as “Completed”.</p></li>
<li><p>Update the order’s status to “Delivered”</p></li>
<li><p>Releasing the reserved stocks for the order. Decrease the
physical stocks of books contained in the order by the shipped quantity,
leaving ATS unchanged.</p></li>
</ul></td>
</tr>
</tbody>
</table>

### Terminating packaging task \[assigned\]

<table>
<colgroup>
<col style="width: 50%" />
<col style="width: 50%" />
</colgroup>
<thead>
<tr>
<th>System Operation</th>
<th>Terminating packaging task</th>
</tr>
</thead>
<tbody>
<tr>
<th>Related functional requirements</th>
<td>FR-FUL-13</td>
</tr>
<tr>
<th>Parameters</th>
<td><ul>
<li><p>Fulfilment staff ID</p></li>
<li><p>Task ID</p></li>
<li><p>Reason for termination</p></li>
</ul></td>
</tr>
<tr>
<th>Returns</th>
<td>Success/Fail</td>
</tr>
<tr>
<th>Preconditions</th>
<td><ul>
<li><p>There must be an active fulfilment staff account associated with
the inputed ID.</p></li>
<li><p>The staff must log into her/his account.</p></li>
<li><p>The task must be assigned to the fulfilment staff.</p></li>
<li><p>The reason for termination must not be empty.</p></li>
</ul></td>
</tr>
<tr>
<th>Post-conditions</th>
<td><ul>
<li><p>Record the end time of the packaging task.</p></li>
<li><p>Mark the packaging task’s status as “Terminated”.</p></li>
<li><p>Initiating the cancellation the order.</p></li>
</ul></td>
</tr>
</tbody>
</table>

### Terminating the delivery task \[assigned\]

<table>
<colgroup>
<col style="width: 50%" />
<col style="width: 50%" />
</colgroup>
<thead>
<tr>
<th>System Operation</th>
<th>Terminating the delivery task</th>
</tr>
</thead>
<tbody>
<tr>
<th>Related functional requirements</th>
<td>FR-FUL-13</td>
</tr>
<tr>
<th>Parameters</th>
<td><ul>
<li><p>Carrier ID</p></li>
<li><p>Task ID</p></li>
<li><p>Reason for termination</p></li>
</ul></td>
</tr>
<tr>
<th>Returns</th>
<td>Success/Fail</td>
</tr>
<tr>
<th>Preconditions</th>
<td><ul>
<li><p>There must be an active carrier account associated with the
inputed ID.</p></li>
<li><p>The carrier must log into her/his account.</p></li>
<li><p>The task must be assigned to the carrier.</p></li>
<li><p>The reason for termination must not be empty.</p></li>
</ul></td>
</tr>
<tr>
<th>Post-conditions</th>
<td><ul>
<li><p>Record the end time of the delivry task.</p></li>
<li><p>Mark the packaging task’s status as “Terminated”.</p></li>
<li><p>Initiating the cancellation the order.</p></li>
</ul></td>
</tr>
</tbody>
</table>

# Identifying Business Capabilities

This step is inspired by \[1\] and its outputs are essential in dividing
the application into multiple microservices. As described in \[1\], in
business architecture modelling, a business capability is something that
the business does to generate value.

The following lists the business capabilities of the ecommerce bookstore
system:

1.  Account management

    1.  Customer account management

    2.  Employee account management: managing accounts for an inventory
        manager, warehouse staffs, fulfillment staffs, carriers, and a
        system admin.

2.  Inventory Management

    1.  Catalogue Management: managing information about books, authors,
        book categories.

    2.  Stock Management: Stock replenishment and cycle counting.

3.  Order taking and fullfilment

    1.  Order management: enabling the customers to create orders, view
        them, and cancel them.

    2.  Order fulfillment: enabling the employees to package and deliver
        confirmed orders.

4.  

# Defining microservices

This step is inspired by \[1\]. The approach taken from \[1\] is
decomposing the system into microservice around the the identified
business capabilities. More specifically, each business capability or a
group of related business capabilities is mapped to a microservice.

The following is the mapping from the identified business capabilities
of ecommerce bookstore into the system’s microservices:

- Customer account management -\> Customer Service.

- Employee account management -\> Employee Service.

- Inventory management -\> Inventory Service.

- Order management -\> Order Management Service.

- Order fulfillment -\> Order Fulfillment Service.

# Defining service APIs

This step is inspired from \[1\]. The details steps to define APIs for
microservices are as followed:

- Assign each system operation to a microservice. Each system operation
  assigned to a microservice can be think of as an API endpoint to
  process the system operation and the microservice is the entry point
  to process the operation.

- After that, decide whether the microservice need to collaborate with
  other microservices to process the system operation. If collaborations
  are required, then determine what API endpoints the other
  microservices must provide in order to support the collaborations.

## Assigning system operations to the microservice

<table>
<colgroup>
<col style="width: 50%" />
<col style="width: 50%" />
</colgroup>
<thead>
<tr>
<th style="text-align: center;"><strong>Microservice</strong></th>
<th style="text-align: center;"><strong>Operations</strong></th>
</tr>
</thead>
<tbody>
<tr>
<th>Customer Service</th>
<td><ul>
<li><p>[done]Customer registration</p></li>
<li><p>[done]Customer account activation</p></li>
<li><p>[done] Viewing customer account</p></li>
<li><p>[done] Updating customer account</p></li>
<li><p>[done] Changing customer account password</p></li>
<li><p>[api gateway] Create reset password token</p></li>
<li><p>[api gateway] Resetting password</p></li>
</ul></td>
</tr>
<tr>
<th>Employee Service</th>
<td><ul>
<li><p>Creating a new employee account</p></li>
</ul></td>
</tr>
<tr>
<th>Inventory Service</th>
<td><ul>
<li><p>Manually creating an author</p></li>
<li><p>Automatic book import</p></li>
<li><p>Manually creating a book</p></li>
<li><p>Modifying book</p></li>
<li><p>Deleting a book</p></li>
<li><p>Viewing details of a book category</p></li>
<li><p>Creating an additional book category</p></li>
<li><p>Modifying a book category</p></li>
<li><p>Deleting a book category</p></li>
<li><p>Modifying parent-child relationship of a book category</p></li>
<li><p>Creating cycle count task</p></li>
<li><p>Performing cycle-couting task</p></li>
<li><p>Approving/Rejecting cycle-counting tasking report</p></li>
<li><p>Replenish the stock</p></li>
<li><p>Viewing book details</p></li>
<li><p>Searching book by title</p></li>
<li><p>Advanced book searching</p></li>
<li><p>Browsing by product categories</p></li>
</ul></td>
</tr>
<tr>
<th>Order Management Service</th>
<td><ul>
<li><p>Viewing purchasing history</p></li>
<li><p>Viewing an order’s detail</p></li>
<li><p>Adding book to cart</p></li>
<li><p>Viewing cart</p></li>
<li><p>Modifying cart</p></li>
<li><p>Checking out a cart</p></li>
<li><p>Collecting delivery information for order checkout</p></li>
<li><p>Order payment</p></li>
<li><p>Order line reconcilation</p></li>
<li><p>Cancelling an order</p></li>
</ul></td>
</tr>
<tr>
<th>Order Fulfillment Service</th>
<td><ul>
<li><p>Viewing assigned packaging tasks</p></li>
<li><p>Searching for assgined packaging tasks</p></li>
<li><p>View packaging task details</p></li>
<li><p>Picking a book line</p></li>
<li><p>Notifying the completion of packaging</p></li>
<li><p>Viewing open assigned delivery tasks</p></li>
<li><p>Searching for assgined delivery tasks</p></li>
<li><p>View delivery task details</p></li>
<li><p>Notifying the completion of delivery</p></li>
<li><p>Terminating packaging task</p></li>
<li><p>Terminating the delivery task</p></li>
</ul></td>
</tr>
</tbody>
</table>

## Determining the APIs required to support collaborations between microservices

<table>
<colgroup>
<col style="width: 33%" />
<col style="width: 33%" />
<col style="width: 33%" />
</colgroup>
<thead>
<tr>
<th style="text-align: center;"><strong>Microservice</strong></th>
<th style="text-align: center;"><strong>System operation</strong></th>
<th style="text-align: center;"><strong>Collaborator</strong></th>
</tr>
</thead>
<tbody>
<tr>
<th rowspan="7">Customer Service</th>
<td>Customer registration</td>
<td></td>
</tr>
<tr>
<td>Customer account activation</td>
<td></td>
</tr>
<tr>
<td>Viewing customer account</td>
<td></td>
</tr>
<tr>
<td>Updating customer account</td>
<td></td>
</tr>
<tr>
<td>Changing customer account password</td>
<td></td>
</tr>
<tr>
<td>Create reset password token</td>
<td></td>
</tr>
<tr>
<td>Resetting password</td>
<td></td>
</tr>
<tr>
<th>Employee Service</th>
<td>Creating a new employee account</td>
<td></td>
</tr>
<tr>
<th rowspan="18">Inventory Service</th>
<td>Manually creating an author</td>
<td></td>
</tr>
<tr>
<td>Automatic book import</td>
<td></td>
</tr>
<tr>
<td>Manually creating a book</td>
<td></td>
</tr>
<tr>
<td>Modifying book</td>
<td></td>
</tr>
<tr>
<td>Deleting a book</td>
<td><ul>
<li><p>Order Management Service: is there any order, cart associated
with the book</p></li>
</ul></td>
</tr>
<tr>
<td>Viewing details of a book category</td>
<td></td>
</tr>
<tr>
<td>Creating an additional book category</td>
<td><ul>
<li><p>Employee Service: is there any active inventory manager
associated with this ID.</p></li>
</ul></td>
</tr>
<tr>
<td>Modifying a book category</td>
<td><ul>
<li><p>Employee Service: is there any active inventory manager
associated with this ID.</p></li>
</ul></td>
</tr>
<tr>
<td>Deleting a book category</td>
<td><ul>
<li><p>Employee Service: is there any active inventory manager
associated with this ID.</p></li>
</ul></td>
</tr>
<tr>
<td>Modifying parent-child relationship of a book category</td>
<td><ul>
<li><p>Employee Service: is there any active inventory manager
associated with this ID.</p></li>
</ul></td>
</tr>
<tr>
<td>Creating cycle count task</td>
<td><ul>
<li><p>Employee Service: is there any active inventory manager
associated with this ID.</p></li>
<li><p>Uniformally and automatically assign the count task to an active
warehouse staff 🡺 Employee service: get active warehouse staff</p></li>
<li><p>Order Management Service: get the being-delivered stock of a book
ID. 🡺 the number of copies of the ISBN that are in orders which are
already being shipped to the customers.</p></li>
<li><p>Order Management Service: increase the number of cycle-counting
stalling by one for <del>“Confirmed”,</del> “Being packaged” orders
containing a book ID.</p></li>
</ul></td>
</tr>
<tr>
<td>Performing cycle-couting task</td>
<td><ul>
<li><p>Employee Service: is there any active warehouse staff associated
with this ID.</p></li>
<li><p>Order Management Service: decrease the number of cycle-counting
stalling by one for “Being packaged” orders containing a book
ID.</p></li>
<li><p>Employee service: Get current active Inventory Manager account. 🡺
Notification Service: Notify the Inventory Manager about the
cycle-counting task report.</p></li>
</ul></td>
</tr>
<tr>
<td>Approving/Rejecting cycle-counting tasking report</td>
<td><ul>
<li><p>Employee Service: is there any active inventory manager
associated with this ID.</p></li>
</ul></td>
</tr>
<tr>
<td>Replenish the stock</td>
<td><ul>
<li><p>Employee Service: is there any active inventory manager
associated with this ID.</p></li>
</ul></td>
</tr>
<tr>
<td>Viewing book details</td>
<td><ul>
<li><p>Employee Service: is there any active inventory manager
associated with this ID.</p></li>
</ul></td>
</tr>
<tr>
<td>Searching book by title</td>
<td></td>
</tr>
<tr>
<td>Advanced book searching</td>
<td></td>
</tr>
<tr>
<td>Browsing by product categories</td>
<td></td>
</tr>
<tr>
<th rowspan="11">Order Management Service</th>
<td>Viewing purchasing history</td>
<td><ul>
<li><p>Customer service: there must be an active customer account
associated with the customer ID.</p></li>
</ul></td>
</tr>
<tr>
<td>Viewing an order’s detail</td>
<td><ul>
<li><p>Customer service: there must be an active customer account
associated with the customer ID.</p></li>
</ul></td>
</tr>
<tr>
<td>Adding book to cart</td>
<td><ul>
<li><p>Customer service: there must be an active customer account
associated with the customer ID.</p></li>
<li><p>Inventory service: Can I add N new items of a book ID with
already M items in my cart?</p></li>
</ul></td>
</tr>
<tr>
<td>Viewing cart</td>
<td><ul>
<li><p>Customer service: there must be an active customer account
associated with the customer ID.</p></li>
<li><p>Inventory service: Refetch the availability, status and price of
an added book ID.</p></li>
</ul></td>
</tr>
<tr>
<td>Modifying cart</td>
<td><ul>
<li><p>Customer service: there must be an active customer account
associated with the customer ID.</p></li>
<li><p>Inventory service: get updated price for book ID.</p></li>
<li><p>Inventory service: Can I add N new items of a book ID with
already M items in my cart?</p></li>
</ul></td>
</tr>
<tr>
<td>Checking out a cart</td>
<td><ul>
<li><p>Customer service: there must be an active customer account
associated with the customer ID.</p></li>
<li><p>Inventory service: does a book ID exceed its ATS?</p></li>
</ul></td>
</tr>
<tr>
<td>Collecting delivery information for order checkout</td>
<td><ul>
<li><p>Customer service: there must be an active customer account
associated with the customer ID.</p></li>
<li><p>Inventory service: does a book ID exceed its ATS?</p></li>
</ul></td>
</tr>
<tr>
<td>Order payment</td>
<td><ul>
<li><p>Inventory service: does a book ID exceed its ATS?</p></li>
<li><p>Inventory service: create reservations for an Order ID.</p></li>
<li><p>Order fulfillment service: assign order packaging task for an
order ID.</p></li>
</ul></td>
</tr>
<tr>
<td>Order line reconcilation</td>
<td><ul>
<li><p>Customer service: there must be an active customer account
associated with the customer ID.</p></li>
<li><p>Inventory service: get updated price for book ID.</p></li>
<li><p>Inventory service: does a book ID exceed its ATS?</p></li>
<li></li>
</ul></td>
</tr>
<tr>
<td>Cancelling an order</td>
<td><ul>
<li><p>Customer service: there must be an active customer account
associated with the customer ID.</p></li>
<li><p>Employee service: is there any active fulfillment staff account
associated with the fulfillment staff ID?</p></li>
<li><p>Order fulfillment service: is the fulfillment staff ID assigned
to the packaging task of Order ID and the task status is “Being
packaged”?</p></li>
<li><p>Employee service: is there any active carrier account associated
with the carrier ID?</p></li>
<li><p>Order fulfillment service: is the carrier ID assigned to the
delivery task of Order ID and task status is “Being delivered”?</p></li>
<li><p>Inventory service: release reservations for an Order id.</p></li>
</ul></td>
</tr>
<tr>
<td></td>
<td></td>
</tr>
<tr>
<th rowspan="11">Order Fulfillment Service</th>
<td>Viewing assigned packaging tasks</td>
<td><ul>
<li><p>Employee service: is there any active fulfillment staff account
associated with the fulfillment staff ID?</p></li>
</ul></td>
</tr>
<tr>
<td>Searching for assgined packaging tasks</td>
<td><ul>
<li><p>Employee service: is there any active fulfillment staff account
associated with the fulfillment staff ID?</p></li>
</ul></td>
</tr>
<tr>
<td>View packaging task details</td>
<td><ul>
<li><p>Employee service: is there any active fulfillment staff account
associated with the fulfillment staff ID?</p></li>
<li><p>Order management service: is the order stalled or not?</p></li>
</ul></td>
</tr>
<tr>
<td>Picking a book line</td>
<td><ul>
<li><p>Employee service: is there any active fulfillment staff account
associated with the fulfillment staff ID?</p></li>
<li><p>Order management service: is the order stalled or not?</p></li>
</ul></td>
</tr>
<tr>
<td>Notifying the completion of packaging</td>
<td><ul>
<li><p>Employee service: is there any active fulfillment staff account
associated with the fulfillment staff ID?</p></li>
</ul></td>
</tr>
<tr>
<td>Viewing open assigned delivery tasks</td>
<td><ul>
<li><p>Employee service: is there any active carrier account associated
with the carrier ID?</p></li>
</ul></td>
</tr>
<tr>
<td>Searching for assgined delivery tasks</td>
<td><ul>
<li><p>Employee service: is there any active carrier account associated
with the carrier ID?</p></li>
</ul></td>
</tr>
<tr>
<td>View delivery task details</td>
<td><ul>
<li><p>Employee service: is there any active carrier account associated
with the carrier ID?</p></li>
</ul></td>
</tr>
<tr>
<td>Notifying the completion of delivery</td>
<td><ul>
<li><p>Employee service: is there any active carrier account associated
with the carrier ID?</p></li>
<li><p>Inventory service: release reservations for an Order id.</p></li>
</ul></td>
</tr>
<tr>
<td>Terminating packaging task</td>
<td><ul>
<li><p>Employee service: is there any active fulfillment staff account
associated with the carrier ID?</p></li>
<li><p>Order Management service: cancel an Order ID.</p></li>
</ul></td>
</tr>
<tr>
<td>Terminating the delivery task</td>
<td><ul>
<li><p>Employee service: is there any active carrier account associated
with the carrier ID?</p></li>
<li><p>Order Management service: cancel an Order ID.</p></li>
</ul></td>
</tr>
</tbody>
</table>

# References

\[1\] C. Richardson*, Microservices Patterns: With Examples in Java*.
Shelter Island, NY, USA: Manning Publications, 2018.

\[2\] S. Brown, *The C4 Model*. Santa Rosa, CA, USA: O'Reilly Media,
Inc., 2026.

\[3\] A list of brief book overview:
<https://www.barnesandnoble.com/search?q=database> ,
<https://www.waterstones.com/books/search/term/database>

\[4\] Browsing books by categories:
<https://www.barnesandnoble.com/collections/books/18th-century-american-fiction/18th-century-american-fiction-1>
