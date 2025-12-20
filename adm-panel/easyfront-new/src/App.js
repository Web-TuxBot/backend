// import React, { useState, useEffect } from 'react';
// import axios from 'axios';
// import './App.css';

// const API_URL = 'http://localhost:8080/api';

// function App() {
//   const [users, setUsers] = useState([]);
//   const [newUser, setNewUser] = useState({ email: '', password: '' });
//   const [loading, setLoading] = useState(false);

//   // Новые состояния для обновления пользователя
// const [editingUser, setEditingUser] = useState(null); // Какой пользователь редактируется
// const [updateUserData, setUpdateUserData] = useState({ email: '', password: '' }); // Данные для обновления
// const [isEditing, setIsEditing] = useState(false); // Режим редактирования

//   // Загрузка пользователей
//   const fetchUsers = async () => {
//     try {
//       setLoading(true);
//       const response = await axios.get(`${API_URL}/users`);
//       setUsers(response.data);
//     } catch (error) {
//       console.error('Error fetching users:', error);
//     } finally {
//       setLoading(false);
//     }
//   };

//   useEffect(() => {
//     fetchUsers();
//   }, []);

//   // Добавление пользователя
//   const addUser = async (e) => {
//     e.preventDefault();
//     if (!newUser.email || !newUser.password) return;

//     try {
//       const response = await axios.post(`${API_URL}/users`, newUser);
//       setUsers([...users, response.data]);
//       setNewUser({ email: '', password: '' });
//     } catch (error) {
//       console.error('Error adding user:', error);
//     }
//   };

//   // Удаление пользователя
//   const deleteUser = async (id) => {
//     try {
//       await axios.delete(`${API_URL}/users/${id}`);
//       setUsers(users.filter(user => user.id !== id));
//     } catch (error) {
//       console.error('Error deleting user:', error);
//     }
//   };

//   const updateUser = async (id) => {
//     try {
//       await axios.delete(`${API_URL}/users/${id}`);
//       setUsers(users.filter(user => user.id !== id));
//     } catch (error) {
//       console.error('Error deleting user:', error);
//     }
//   };

//   return (
//     <div className="App">
//       <header className="App-header">
//         <h1>User Management System</h1>
//       </header>

//       <div className="container">
//         {/* Форма добавления пользователя */}
//         <form onSubmit={addUser} className="user-form">
//           <h2>Add New User</h2>
//           <div className="form-group">
//             <input
//               type="email"
//               placeholder="Email"
//               value={newUser.email}
//               onChange={(e) => setNewUser({...newUser, email: e.target.value})}
//               required
//             />
//           </div>
//           <div className="form-group">
//             <input
//               type="password"
//               placeholder="Password"
//               value={newUser.password}
//               onChange={(e) => setNewUser({...newUser, password: e.target.value})}
//               required
//             />
//           </div>
//           <button type="submit">Add User</button>
//         </form>

//         {/* Таблица пользователей */}
//         <div className="users-table">
//           <h2>Users List</h2>
//           {loading ? (
//             <p>Loading...</p>
//           ) : (
//             <table>
//               <thead>
//                 <tr>
//                   <th>ID</th>
//                   <th>Email</th>
//                   <th>Password</th>
//                   <th>Actions</th>
//                 </tr>
//               </thead>
//               <tbody>
//                 {users.map(user => (
//                   <tr key={user.id}>
//                     <td>{user.id}</td>
//                     <td>{user.email}</td>
//                     <td>••••••••</td>
//                     <td>
//                       <button 
//                         onClick={() => deleteUser(user.id)}
//                         className="delete-btn"
//                       >
//                         Delete
//                       </button>
//                       {/* <button
//                         onClick={() => } */}
//                     </td>
//                   </tr>
//                 ))}
//               </tbody>
//             </table>
//           )}
//         </div>
//       </div>
//     </div>
//   );
// }

// export default App;


import React, { useState, useEffect } from 'react';
import axios from 'axios';
import './App.css';

const API_URL = 'http://localhost:8080/api';

function App() {
  const [users, setUsers] = useState([]);
  const [newUser, setNewUser] = useState({ email: '', password: '' });
  const [loading, setLoading] = useState(false);
  
  // Состояния для обновления пользователя
  const [editingUser, setEditingUser] = useState(null);
  const [updateUserData, setUpdateUserData] = useState({ email: '', password: '' });
  const [isEditing, setIsEditing] = useState(false);

  // Загрузка пользователей
  const fetchUsers = async () => {
    try {
      setLoading(true);
      const response = await axios.get(`${API_URL}/users`);
      setUsers(response.data);
    } catch (error) {
      console.error('Error fetching users:', error);
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    fetchUsers();
  }, []);

  // Добавление пользователя
  const addUser = async (e) => {
    e.preventDefault();
    if (!newUser.email || !newUser.password) return;

    try {
      const response = await axios.post(`${API_URL}/users`, newUser);
      setUsers([...users, response.data]);
      setNewUser({ email: '', password: '' });
    } catch (error) {
      console.error('Error adding user:', error);
    }
  };

  // Удаление пользователя
  const deleteUser = async (id) => {
    try {
      await axios.delete(`${API_URL}/users/${id}`);
      setUsers(users.filter(user => user.id !== id));
      // Если удаляем редактируемого пользователя, выходим из режима редактирования
      if (editingUser?.id === id) {
        cancelEdit();
      }
    } catch (error) {
      console.error('Error deleting user:', error);
    }
  };

  // Начало редактирования пользователя
  const startEdit = (user) => {
    setEditingUser(user);
    setUpdateUserData({ email: user.email, password: '' }); // Пароль оставляем пустым для безопасности
    setIsEditing(true);
  };

  // Отмена редактирования
  const cancelEdit = () => {
    setEditingUser(null);
    setUpdateUserData({ email: '', password: '' });
    setIsEditing(false);
  };

  // Обновление пользователя
  const updateUser = async (e) => {
    e.preventDefault();
    if (!updateUserData.email) return;

    try {
      const response = await axios.put(
        `${API_URL}/users/${editingUser.id}`, 
        updateUserData
      );
      
      // Обновляем пользователя в списке
      setUsers(users.map(user => 
        user.id === editingUser.id ? response.data : user
      ));
      
      // Выходим из режима редактирования
      cancelEdit();
    } catch (error) {
      console.error('Error updating user:', error);
    }
  };

  // Обработчик изменения полей в форме обновления
  const handleUpdateInputChange = (e) => {
    setUpdateUserData({
      ...updateUserData,
      [e.target.name]: e.target.value
    });
  };

  // Обработчик изменения полей в форме добавления
  const handleAddInputChange = (e) => {
    setNewUser({
      ...newUser,
      [e.target.name]: e.target.value
    });
  };

  return (
    <div className="App">
      <header className="App-header">
        <h1>User Management System</h1>
      </header>

      <div className="container">
        {/* Форма добавления пользователя */}
        {!isEditing && (
          <form onSubmit={addUser} className="user-form">
            <h2>Add New User</h2>
            <div className="form-group">
              <input
                type="email"
                name="email"
                placeholder="Email"
                value={newUser.email}
                onChange={handleAddInputChange}
                required
              />
            </div>
            <div className="form-group">
              <input
                type="password"
                name="password"
                placeholder="Password"
                value={newUser.password}
                onChange={handleAddInputChange}
                required
              />
            </div>
            <button type="submit">Add User</button>
          </form>
        )}

        {/* Форма обновления пользователя */}
        {isEditing && (
          <form onSubmit={updateUser} className="user-form edit-form">
            <h2>Edit User: {editingUser?.email}</h2>
            <div className="form-group">
              <input
                type="email"
                name="email"
                placeholder="Email"
                value={updateUserData.email}
                onChange={handleUpdateInputChange}
                required
              />
            </div>
            <div className="form-group">
              <input
                type="password"
                name="password"
                placeholder="New Password (leave empty to keep current)"
                value={updateUserData.password}
                onChange={handleUpdateInputChange}
              />
            </div>
            <div className="form-buttons">
              <button type="submit" className="save-btn">Save Changes</button>
              <button type="button" onClick={cancelEdit} className="cancel-btn">Cancel</button>
            </div>
          </form>
        )}

        {/* Таблица пользователей */}
        <div className="users-table">
          <h2>Users List</h2>
          {loading ? (
            <p>Loading...</p>
          ) : (
            <table>
              <thead>
                <tr>
                  <th>ID</th>
                  <th>Email</th>
                  <th>Password</th>
                  <th>Actions</th>
                </tr>
              </thead>
              <tbody>
                {users.map(user => (
                  <tr key={user.id} className={editingUser?.id === user.id ? 'editing' : ''}>
                    <td>{user.id}</td>
                    <td>{user.email}</td>
                    <td>••••••••</td>
                    <td>
                      <button 
                        onClick={() => startEdit(user)}
                        className="edit-btn"
                        disabled={isEditing}
                      >
                        Edit
                      </button>
                      <button 
                        onClick={() => deleteUser(user.id)}
                        className="delete-btn"
                        disabled={isEditing && editingUser?.id === user.id}
                      >
                        Delete
                      </button>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          )}
        </div>
      </div>
    </div>
  );
}

export default App;
