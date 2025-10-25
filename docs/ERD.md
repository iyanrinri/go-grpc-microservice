# ERD (Entity Relationship Diagram)

Entities:

- products
  - id: serial PK
  - name: text
  - quantity: int
  - created_at: timestamp
  - updated_at: timestamp

- orders
  - id: serial PK
  - product_id: int (FK -> products.id)
  - quantity: int
  - status: text
  - created_at: timestamp
  - updated_at: timestamp

