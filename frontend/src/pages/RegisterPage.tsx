import { AuthForm } from '../components/AuthForm';
import { AuthLayout } from '../components/AuthLayout';

export function RegisterPage() {
  return (
    <AuthLayout>
      <AuthForm mode="register" />
    </AuthLayout>
  );
}
