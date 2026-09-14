Quiz Title: Remote Procedure Calls Quiz
Quiz description: This is a graded quiz that must be done on your own. You are allowed to use the book from class, but no online resources, no notes from others, and no answers from others.

shuffle answers: true

GROUP
points per question: 10
pick: 10

1. Why can a program not simply write its in-memory representation of an object to a file or a socket?
a) The in-memory layout is compressed, and a reader would need the same library to expand it
b) The in-memory layout is encrypted by the runtime, so another process could not read it
*c) The in-memory layout uses pointers that mean nothing outside the process that made it
d) The in-memory layout is too large to transmit, so it must be reduced before it is sent

2. Why does the book warn against a language's built-in serialization, such as Java's Serializable?
a) It produces output that other programs cannot compress, so stored archives grow faster
b) It cannot represent nested objects, so structured records must be flattened by hand
c) It requires schemas registered in advance, which makes quick prototyping much harder
*d) It ties data to one language, and decoding can instantiate classes an attacker picks

3. What does the book say is ambiguous about the way JSON represents numbers?
a) It stores every number in hexadecimal, so a reader must know the base before parsing
*b) It does not separate integers from floating-point values, and specifies no precision
c) It requires every number to be quoted, so a reader cannot tell them apart from strings
d) It rounds every number to two decimal places, so applications lose accuracy on long values

4. Why does X's API return each post ID as a decimal string as well as a JSON number?
a) Strings sort correctly in every language, while numeric ordering differs between them
b) Strings can carry the leading zeros that the numeric form would silently discard
*c) JavaScript cannot represent integers above 2^53 exactly, so the number parses wrong
d) Strings avoid the byte-order problems that arise when integers cross architectures

5. How do JSON and XML handle binary data, and what does that cost?
*a) They have no binary type, so binary must be Base64-encoded, inflating it by a third
b) They store binary inline as raw bytes, which breaks any parser expecting Unicode text
c) They keep binary in a side file and store a reference, adding a second fetch per record
d) They compress binary before storing it, which hides the size but complicates readers

6. What do binary variants of JSON, such as MessagePack, give up and what do they gain?
a) They drop schemas entirely, so they encode faster but cannot describe the data's shape
b) They drop Unicode support, so they shrink considerably but cannot carry international text
*c) They keep field names in the encoding, so they save only modestly and lose readability
d) They keep human readability, so they debug easily but grow larger than the text original

7. Protocol Buffers requires a schema. How does it then encode an individual field?
a) It writes the field name as text, followed by a type byte and then the encoded value
*b) It writes a tag number from the schema, which stands in for the name the schema declares
c) It writes fields in alphabetical order with no identifiers, relying on the reader to count
d) It writes a hash of the field name, which the reader looks up in a shared schema registry

8. In a Protocol Buffers schema, what may be changed later and what may not?
*a) Field names can be changed freely, but field tag numbers can never be changed
b) Field tag numbers can be changed freely, but field names can never be changed
c) Both names and tags may change, as long as the field keeps the same datatype
d) Neither names nor tags may change once a client has encoded a record with them

9. How does Protocol Buffers let old code read data written by new code?
a) New code writes a second copy of each record using the previous version of the schema
b) New code refuses to add fields until every deployed client has upgraded its schema
c) Old code queries a schema registry and rewrites unknown fields into ones it knows
*d) Old code encounters tag numbers it does not recognize and skips over those fields

10. In Protocol Buffers, what happens when new code reads old data that lacks a newly added field?
a) The decoder raises an error, since the record does not match the schema it was handed
*b) The field is filled in with a default value for its type, such as an empty string
c) The decoder fetches the missing value from a registry that tracks every schema version
d) The record is rejected and set aside in a queue of records that need to be rewritten

11. What rule applies when a field is removed from a Protocol Buffers schema?
a) The field must stay in the schema forever and simply be ignored by every new reader
b) The field's tag number must be reassigned at once so the numbering is left with no gaps
*c) The field's tag number must never be used again by any field that is added later
d) The field can go only after every stored record has been rewritten without it

12. What is unusual about Avro's binary encoding compared with Protocol Buffers?
a) It writes the full field name before every value, which makes records self-describing
*b) It contains no field identifiers at all, so values cannot be parsed without a schema
c) It writes a schema fingerprint before each field so that readers can validate them
d) It pads every field to a fixed width so that readers can skip fields without decoding

13. How does Avro reconcile a writer's schema with a reader's schema that differs from it?
a) It rejects the record unless the two schemas are byte-for-byte identical documents
b) It converts the record to JSON first, then reparses it against the reader's schema
c) It applies the reader's schema positionally, so field order must match in both
*d) It matches fields by name, ignoring extras and filling missing ones with defaults

14. How does an Avro schema express a field that is allowed to be null?
*a) It declares the field as a union type that includes null alongside the other type
b) It marks the field optional, which implicitly permits null as a value for any type
c) It uses a reserved sentinel for each type, such as zero or the empty string
d) It leaves the field out of the schema, so absence from a record indicates null

15. How does an Avro reader obtain the writer's schema?
a) It is always fetched from a central schema registry over the network before decoding
b) It is derived from the data, since Avro records carry their own type information
*c) It depends on context: a file header, a version number, or connection negotiation
d) It is assumed to match the reader's schema, which is why the two must stay in step

16. Beyond producing compact records, what does the book say schema-based encodings give you?
a) A guarantee that encoded records can be read in any language without a special library
*b) Documentation that must stay current, and a compatibility check before deploying
c) Automatic encryption of the fields that the schema marks as sensitive or private
d) A total ordering of records that lets readers merge streams without coordinating

17. Why must the encoding used between services tolerate differences in version?
a) Because each service keeps its own data in a different database engine and schema
b) Because network hardware rewrites payloads as they cross datacenter boundaries
c) Because clients cache responses indefinitely and replay them against new servers
*d) Because services deploy independently, so old and new versions run side by side

18. What does the book say the REST design philosophy emphasizes?
a) Generated client stubs, a binary wire format, and long-lived connections between peers
b) A single endpoint per service, with the operation named in the body of every request
*c) Simple data formats, URLs that identify resources, and HTTP features such as caching
d) Strict schemas at the gateway, which reject any request that does not match the schema

19. What is the fundamental flaw in the RPC model's attempt to resemble a local function call?
a) Local calls can return whole objects, while remote calls carry only primitive values
b) Local calls run on a single thread, while remote calls always require asynchronous code
*c) A network request fails in ways a local call cannot, so the two are not interchangeable
d) A network request must be encrypted, which makes the calling syntax necessarily different

20. What outcome can a network request have that a local function call cannot?
a) It can return a value of a type the caller did not expect from the declared signature
b) It can return before the work finishes, leaving the result to arrive on another thread
c) It can raise an exception that the caller's language has no matching handler to catch
*d) It can time out, leaving the caller unable to tell whether the work was carried out

21. Why is retrying a failed RPC risky?
*a) The request may have succeeded with only the response lost, so the work happens twice
b) The retry may reach a different server, which will not hold the original request's state
c) The retry may arrive before the original, so the server processes them out of order
d) The retry may exhaust the connection pool, which blocks unrelated calls from running

22. Why can a local call pass a pointer where an RPC cannot?
a) Pointers are language-specific, and no RPC framework supports more than one language
b) Pointers change value between calls, so the receiving side would read stale memory
c) Pointers are too large to transmit once an object graph grows beyond a single page
*d) A pointer refers to memory in one process, so arguments must be encoded to be sent

23. What problem does service discovery solve?
*a) A client has to find the address of a service whose instances move or change
b) A client has to decide which version of an API it is entitled to call at run time
c) A client has to convert datatypes between the languages it and the server use
d) A client has to ensure a request runs once even when it retries after a timeout

24. If servers are upgraded before clients, what compatibility does the RPC scheme need?
a) Forward compatibility on requests and backward compatibility on responses
b) Backward compatibility on both requests and responses, in any deployment order
*c) Backward compatibility on requests and forward compatibility on responses
d) Forward compatibility on both requests and responses, in any deployment order

END_GROUP
