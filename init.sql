CREATE TABLE offers (
  id INT AUTO_INCREMENT PRIMARY KEY,
  destination VARCHAR(100) NOT NULL,
  hotel VARCHAR(100) NOT NULL,
  price DECIMAL(10,2) NOT NULL,
  departure_date DATE NOT NULL,
  nights INT NOT NULL
);

INSERT INTO offers (destination, hotel, price, departure_date, nights) VALUES
  ('Mallorca', 'Hotel Sol', 899.00, '2027-05-12', 7),
  ('Kreta', 'Aegean Blue Resort', 1149.00, '2027-06-03', 10),
  ('Lissabon', 'Casa do Rio', 649.00, '2027-04-18', 4);