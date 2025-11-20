import { useState, useEffect } from 'react';
import { LineChart, Line, XAxis, YAxis, CartesianGrid, Tooltip, ResponsiveContainer } from 'recharts';

function App() {
  const [data, setData] = useState([]);

  useEffect(() => {
    fetch('http://localhost:8080/history')
      .then(response => response.json())
      .then(jsonData => {
        const formattedData = jsonData.reverse().map(item => ({
          time: item.timestamp.split(' ')[1],
          price: item.price
        }));
        setData(formattedData);
      })
      .catch(error => console.error('Error:', error));
  }, []);

  return (
    <div style={{ padding: '50px', fontFamily: 'sans-serif', textAlign: 'center' }}>
      <h1>Bitcoin Price Tracker</h1>
      <p>Powerd by Go (Gin) & React</p>
      
      {div }
      <div style={{ width: '100%', height: 400, marginTop: '30px', paddingLeft: '20px'}}>
        <ResponsiveContainer>
          <LineChart data={data} >
            <CartesianGrid strokeDasharray="3 3" />
            <XAxis dataKey="time" />
            <YAxis domain={['auto', 'auto']} /> {}
            <Tooltip />
            <Line 
              type="monotone" 
              dataKey="price" 
              stroke="#8884d8" 
              strokeWidth={3} 
              activeDot={{ r: 8 }} 
            />
          </LineChart>
        </ResponsiveContainer>
      </div>
    </div>
  );
}

export default App;